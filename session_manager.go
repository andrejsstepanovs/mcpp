package mcpp

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// DefaultSessionManager implements the SessionManager interface
type DefaultSessionManager struct {
	sessions map[string]Session
	configs  map[string]ServerConfig
	stats    map[string]SessionStats
	mutex    sync.RWMutex
	logger   Logger
	
	// Configuration
	maxSessions    int
	healthInterval time.Duration
	
	// Background tasks
	healthTicker   *time.Ticker
	stopHealth     chan struct{}
	healthRunning  bool
}

// NewSessionManager creates a new DefaultSessionManager
func NewSessionManager(logger Logger) *DefaultSessionManager {
	sm := &DefaultSessionManager{
		sessions:       make(map[string]Session),
		configs:        make(map[string]ServerConfig),
		stats:          make(map[string]SessionStats),
		logger:         logger,
		maxSessions:    100, // Default max sessions
		healthInterval: 30 * time.Second, // Default health check interval
		stopHealth:     make(chan struct{}),
	}
	
	// Start background health checking
	sm.startHealthChecking()
	
	return sm
}

// GetSession returns an existing session or creates a new one
func (sm *DefaultSessionManager) GetSession(serverName string) (Session, error) {
	sm.mutex.RLock()
	if session, exists := sm.sessions[serverName]; exists {
		if session.IsAlive() {
			sm.mutex.RUnlock()
			sm.logger.Debug("Reusing existing session", Field{Key: "server", Value: serverName})
			return session, nil
		}
		// Session is dead, will clean it up after releasing read lock
		sm.mutex.RUnlock()
		
		// Clean up dead session
		sm.mutex.Lock()
		sm.cleanupDeadSession(serverName)
		sm.mutex.Unlock()
	} else {
		sm.mutex.RUnlock()
	}
	
	// Need to create new session
	config, exists := sm.configs[serverName]
	if !exists {
		return nil, NewMCPError(ErrorTypeConfiguration, "SERVER_NOT_CONFIGURED", 
			fmt.Sprintf("Server '%s' is not configured", serverName), nil, 
			map[string]any{"serverName": serverName})
	}
	
	return sm.CreateSession(serverName, config)
}

// CreateSession creates a new session for the specified server
func (sm *DefaultSessionManager) CreateSession(serverName string, config ServerConfig) (Session, error) {
	sm.mutex.Lock()
	defer sm.mutex.Unlock()
	
	// Check if we're at max sessions
	if len(sm.sessions) >= sm.maxSessions {
		return nil, NewMCPError(ErrorTypeConnection, "MAX_SESSIONS_REACHED",
			fmt.Sprintf("Maximum number of sessions (%d) reached", sm.maxSessions), nil,
			map[string]any{"maxSessions": sm.maxSessions, "currentSessions": len(sm.sessions)})
	}
	
	// Store config for future use
	sm.configs[serverName] = config
	
	// Create new session based on transport type
	var session Session
	var err error
	
	switch config.Transport {
	case "stdio":
		session, err = sm.createStdioSession(serverName, config)
	case "http", "sse":
		return nil, NewMCPError(ErrorTypeConfiguration, "TRANSPORT_NOT_IMPLEMENTED",
			fmt.Sprintf("Transport '%s' is not yet implemented", config.Transport), nil,
			map[string]any{"transport": config.Transport})
	default:
		return nil, NewMCPError(ErrorTypeConfiguration, "UNKNOWN_TRANSPORT",
			fmt.Sprintf("Unknown transport type: %s", config.Transport), nil,
			map[string]any{"transport": config.Transport})
	}
	
	if err != nil {
		return nil, err
	}
	
	// Initialize session statistics
	stats := NewSessionStats(serverName)
	sm.stats[serverName] = stats
	
	// Store session
	sm.sessions[serverName] = session
	
	sm.logger.Info("Created new session", 
		Field{Key: "server", Value: serverName},
		Field{Key: "transport", Value: config.Transport})
	
	return session, nil
}

// createStdioSession creates a new stdio-based session
func (sm *DefaultSessionManager) createStdioSession(serverName string, config ServerConfig) (Session, error) {
	transport := NewStdioTransport(config)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	
	stdioSession, err := transport.startSession(ctx)
	if err != nil {
		return nil, NewMCPError(ErrorTypeConnection, "SESSION_START_FAILED",
			fmt.Sprintf("Failed to start stdio session for server '%s'", serverName), err,
			map[string]any{"serverName": serverName, "command": config.Command})
	}
	
	// Wrap in enhanced session
	enhancedSession := &EnhancedSession{
		stdioSession: stdioSession,
		serverName:   serverName,
		config:       config,
		stats:        NewSessionStats(serverName),
		logger:       sm.logger.With(Field{Key: "server", Value: serverName}),
		retryPolicy:  getDefaultRetryPolicy(),
	}
	
	// Initialize the session
	ctx, cancel = context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	
	err = enhancedSession.Initialize(ctx)
	if err != nil {
		enhancedSession.Close()
		return nil, NewMCPError(ErrorTypeProtocol, "SESSION_INIT_FAILED",
			fmt.Sprintf("Failed to initialize session for server '%s'", serverName), err,
			map[string]any{"serverName": serverName})
	}
	
	// Mark as connected in stats
	if enhancedSession.stdioSession.cmd != nil && enhancedSession.stdioSession.cmd.Process != nil {
		enhancedSession.stats.MarkConnected(enhancedSession.stdioSession.cmd.Process.Pid)
	}
	
	return enhancedSession, nil
}

// CloseSession closes a specific server session
func (sm *DefaultSessionManager) CloseSession(serverName string) error {
	sm.mutex.Lock()
	defer sm.mutex.Unlock()
	
	session, exists := sm.sessions[serverName]
	if !exists {
		return NewMCPError(ErrorTypeValidation, "SESSION_NOT_FOUND",
			fmt.Sprintf("Session for server '%s' not found", serverName), nil,
			map[string]any{"serverName": serverName})
	}
	
	err := session.Close()
	delete(sm.sessions, serverName)
	
	// Mark as disconnected in stats
	if stats, exists := sm.stats[serverName]; exists {
		stats.MarkDisconnected()
		sm.stats[serverName] = stats
	}
	
	sm.logger.Info("Closed session", Field{Key: "server", Value: serverName})
	
	if err != nil {
		return NewMCPError(ErrorTypeConnection, "SESSION_CLOSE_FAILED",
			fmt.Sprintf("Failed to close session for server '%s'", serverName), err,
			map[string]any{"serverName": serverName})
	}
	
	return nil
}

// CloseAllSessions closes all active sessions
func (sm *DefaultSessionManager) CloseAllSessions() error {
	sm.mutex.Lock()
	defer sm.mutex.Unlock()
	
	// Stop health checking
	sm.stopHealthChecking()
	
	var errors []error
	for serverName, session := range sm.sessions {
		if err := session.Close(); err != nil {
			errors = append(errors, fmt.Errorf("failed to close session for %s: %w", serverName, err))
		}
		
		// Mark as disconnected in stats
		if stats, exists := sm.stats[serverName]; exists {
			stats.MarkDisconnected()
			sm.stats[serverName] = stats
		}
	}
	
	// Clear all sessions
	sm.sessions = make(map[string]Session)
	
	sm.logger.Info("Closed all sessions", Field{Key: "count", Value: len(sm.sessions)})
	
	if len(errors) > 0 {
		return NewMCPError(ErrorTypeConnection, "BULK_CLOSE_FAILED",
			fmt.Sprintf("Failed to close %d sessions", len(errors)), nil,
			map[string]any{"errors": errors})
	}
	
	return nil
}

// HealthCheck performs health checks on all sessions
func (sm *DefaultSessionManager) HealthCheck(ctx context.Context) map[string]error {
	sm.mutex.RLock()
	sessions := make(map[string]Session)
	for name, session := range sm.sessions {
		sessions[name] = session
	}
	sm.mutex.RUnlock()
	
	results := make(map[string]error)
	
	for serverName, session := range sessions {
		if !session.IsAlive() {
			results[serverName] = NewMCPError(ErrorTypeConnection, "SESSION_DEAD",
				fmt.Sprintf("Session for server '%s' is not alive", serverName), nil,
				map[string]any{"serverName": serverName})
			
			// Clean up dead session
			sm.mutex.Lock()
			sm.cleanupDeadSession(serverName)
			sm.mutex.Unlock()
		} else {
			// Session is alive, update stats
			sm.mutex.Lock()
			if stats, exists := sm.stats[serverName]; exists {
				stats.LastActivity = time.Now()
				sm.stats[serverName] = stats
			}
			sm.mutex.Unlock()
		}
	}
	
	return results
}

// GetStats returns statistics for all sessions
func (sm *DefaultSessionManager) GetStats() map[string]SessionStats {
	sm.mutex.RLock()
	defer sm.mutex.RUnlock()
	
	// Return a copy of stats
	statsCopy := make(map[string]SessionStats)
	for name, stats := range sm.stats {
		statsCopy[name] = stats
	}
	
	return statsCopy
}

// cleanupDeadSession removes a dead session (must be called with write lock held)
func (sm *DefaultSessionManager) cleanupDeadSession(serverName string) {
	if session, exists := sm.sessions[serverName]; exists {
		session.Close() // Best effort close
		delete(sm.sessions, serverName)
		
		// Mark as disconnected in stats
		if stats, exists := sm.stats[serverName]; exists {
			stats.MarkDisconnected()
			sm.stats[serverName] = stats
		}
		
		sm.logger.Warn("Cleaned up dead session", Field{Key: "server", Value: serverName})
	}
}

// startHealthChecking starts the background health checking goroutine
func (sm *DefaultSessionManager) startHealthChecking() {
	if sm.healthRunning {
		return
	}
	
	sm.healthTicker = time.NewTicker(sm.healthInterval)
	sm.healthRunning = true
	
	go func() {
		defer func() {
			sm.healthRunning = false
		}()
		
		for {
			select {
			case <-sm.healthTicker.C:
				ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
				errors := sm.HealthCheck(ctx)
				cancel()
				
				if len(errors) > 0 {
					sm.logger.Warn("Health check found issues", 
						Field{Key: "errorCount", Value: len(errors)})
				}
				
			case <-sm.stopHealth:
				sm.healthTicker.Stop()
				return
			}
		}
	}()
}

// stopHealthChecking stops the background health checking
func (sm *DefaultSessionManager) stopHealthChecking() {
	if !sm.healthRunning {
		return
	}
	
	close(sm.stopHealth)
	sm.stopHealth = make(chan struct{}) // Reset for potential restart
}

// SetMaxSessions sets the maximum number of concurrent sessions
func (sm *DefaultSessionManager) SetMaxSessions(max int) {
	sm.mutex.Lock()
	defer sm.mutex.Unlock()
	sm.maxSessions = max
}

// SetHealthInterval sets the health check interval
func (sm *DefaultSessionManager) SetHealthInterval(interval time.Duration) {
	sm.mutex.Lock()
	defer sm.mutex.Unlock()
	
	if sm.healthRunning {
		sm.stopHealthChecking()
		sm.healthInterval = interval
		sm.startHealthChecking()
	} else {
		sm.healthInterval = interval
	}
}

// getDefaultRetryPolicy returns a default retry policy
func getDefaultRetryPolicy() *RetryPolicy {
	return &RetryPolicy{
		MaxAttempts:     3,
		InitialDelay:    100 * time.Millisecond,
		MaxDelay:        5 * time.Second,
		BackoffFactor:   2.0,
		RetryableErrors: []ErrorType{ErrorTypeConnection, ErrorTypeTimeout},
	}
}