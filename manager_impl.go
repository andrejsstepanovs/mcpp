package mcpp

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// DefaultManager implements the Manager interface for advanced multi-server management
type DefaultManager struct {
	sessionManager SessionManager
	config         *Config
	logger         Logger
	mutex          sync.RWMutex
	running        bool
}

// NewManager creates a new Manager instance with the provided configuration
func NewManager(config *Config, logger Logger) *DefaultManager {
	if logger == nil {
		logger = NewDefaultLogger()
	}
	
	sessionManager := NewSessionManager(logger)
	
	return &DefaultManager{
		sessionManager: sessionManager,
		config:         config,
		logger:         logger,
		running:        false,
	}
}

// NewManagerFromFile creates a new Manager instance by loading configuration from a file
func NewManagerFromFile(configPath string, logger Logger) (*DefaultManager, error) {
	if logger == nil {
		logger = NewDefaultLogger()
	}
	
	loader := NewConfigLoader(logger)
	config, err := loader.LoadFromFile(configPath)
	if err != nil {
		return nil, NewMCPError(ErrorTypeConfiguration, "CONFIG_LOAD_FAILED",
			fmt.Sprintf("Failed to load configuration from %s", configPath), err,
			map[string]any{"configPath": configPath})
	}
	
	err = loader.Validate(config)
	if err != nil {
		return nil, NewMCPError(ErrorTypeValidation, "CONFIG_INVALID",
			"Configuration validation failed", err,
			map[string]any{"configPath": configPath})
	}
	
	return NewManager(config, logger), nil
}

// AddServer adds a new server configuration at runtime
func (m *DefaultManager) AddServer(name string, config ServerConfig) error {
	m.mutex.Lock()
	defer m.mutex.Unlock()
	
	if m.config.Servers == nil {
		m.config.Servers = make(map[string]ServerConfig)
	}
	
	// Check if server already exists
	if _, exists := m.config.Servers[name]; exists {
		return NewMCPError(ErrorTypeValidation, "SERVER_ALREADY_EXISTS",
			fmt.Sprintf("Server '%s' already exists", name), nil,
			map[string]any{"serverName": name})
	}
	
	// Validate server configuration
	loader := NewConfigLoader(m.logger)
	tempConfig := &Config{
		Servers: map[string]ServerConfig{name: config},
		Global:  m.config.Global,  // Include existing global config
		Logging: m.config.Logging, // Include existing logging config
	}
	if err := loader.Validate(tempConfig); err != nil {
		return NewMCPError(ErrorTypeValidation, "INVALID_SERVER_CONFIG",
			fmt.Sprintf("Invalid configuration for server '%s'", name), err,
			map[string]any{"serverName": name})
	}
	
	// Add server to configuration
	m.config.Servers[name] = config
	
	m.logger.Info("Added server configuration", 
		Field{Key: "server", Value: name},
		Field{Key: "transport", Value: config.Transport})
	
	// If manager is running, create session immediately
	if m.running && !config.Disabled {
		_, err := m.sessionManager.CreateSession(name, config)
		if err != nil {
			// Remove from config if session creation fails
			delete(m.config.Servers, name)
			return NewMCPError(ErrorTypeConnection, "SESSION_CREATION_FAILED",
				fmt.Sprintf("Failed to create session for server '%s'", name), err,
				map[string]any{"serverName": name})
		}
		
		m.logger.Info("Created session for new server", Field{Key: "server", Value: name})
	}
	
	return nil
}

// RemoveServer removes a server and closes its connection
func (m *DefaultManager) RemoveServer(name string) error {
	m.mutex.Lock()
	defer m.mutex.Unlock()
	
	// Check if server exists
	if _, exists := m.config.Servers[name]; !exists {
		return NewMCPError(ErrorTypeValidation, "SERVER_NOT_FOUND",
			fmt.Sprintf("Server '%s' not found", name), nil,
			map[string]any{"serverName": name})
	}
	
	// Close session if it exists
	err := m.sessionManager.CloseSession(name)
	if err != nil {
		m.logger.Warn("Failed to close session during server removal", 
			Field{Key: "server", Value: name},
			Field{Key: "error", Value: err.Error()})
	}
	
	// Remove from configuration
	delete(m.config.Servers, name)
	
	m.logger.Info("Removed server", Field{Key: "server", Value: name})
	
	return nil
}

// ListServers returns the names of all configured servers
func (m *DefaultManager) ListServers() []string {
	m.mutex.RLock()
	defer m.mutex.RUnlock()
	
	servers := make([]string, 0, len(m.config.Servers))
	for name := range m.config.Servers {
		servers = append(servers, name)
	}
	
	return servers
}

// ListAllTools returns tools from all servers with server information
func (m *DefaultManager) ListAllTools(ctx context.Context) ([]Tool, error) {
	m.mutex.RLock()
	defer m.mutex.RUnlock()
	
	if !m.running {
		return nil, NewMCPError(ErrorTypeConnection, "MANAGER_NOT_STARTED",
			"Manager is not started", nil, nil)
	}
	
	var allTools []Tool
	stats := m.sessionManager.GetStats()
	
	for serverName, serverStats := range stats {
		if !serverStats.Connected {
			m.logger.Warn("Skipping disconnected server", Field{Key: "server", Value: serverName})
			continue
		}
		
		session, err := m.sessionManager.GetSession(serverName)
		if err != nil {
			m.logger.Error("Failed to get session for server", 
				Field{Key: "server", Value: serverName},
				Field{Key: "error", Value: err.Error()})
			continue
		}
		
		mcpTools, err := session.ListTools(ctx)
		if err != nil {
			m.logger.Error("Failed to list tools from server", 
				Field{Key: "server", Value: serverName},
				Field{Key: "error", Value: err.Error()})
			continue
		}
		
		// Convert MCP tools to our Tool format with server information
		for _, mcpTool := range mcpTools {
			tool := NewTool(mcpTool, serverName)
			tool.Name = fmt.Sprintf("%s-%s", serverName, mcpTool.Name)
			tool.Metadata["originalName"] = mcpTool.Name
			tool.Metadata["serverName"] = serverName
			allTools = append(allTools, tool)
		}
	}
	
	m.logger.Debug("Listed all tools", 
		Field{Key: "toolCount", Value: len(allTools)},
		Field{Key: "serverCount", Value: len(stats)})
	
	return allTools, nil
}

// CallTool executes a tool on a specific server
func (m *DefaultManager) CallTool(ctx context.Context, serverName, toolName string, args map[string]any) (*ToolResult, error) {
	m.mutex.RLock()
	defer m.mutex.RUnlock()
	
	if !m.running {
		return nil, NewMCPError(ErrorTypeConnection, "MANAGER_NOT_STARTED",
			"Manager is not started", nil, nil)
	}
	
	// Check if server exists in configuration
	if _, exists := m.config.Servers[serverName]; !exists {
		return nil, NewMCPError(ErrorTypeValidation, "SERVER_NOT_CONFIGURED",
			fmt.Sprintf("Server '%s' is not configured", serverName), nil,
			map[string]any{"serverName": serverName})
	}
	
	// Get session for the server
	session, err := m.sessionManager.GetSession(serverName)
	if err != nil {
		return nil, NewMCPError(ErrorTypeConnection, "SESSION_NOT_FOUND",
			fmt.Sprintf("Failed to get session for server '%s'", serverName), err,
			map[string]any{"serverName": serverName, "toolName": toolName})
	}
	
	// Record start time for duration tracking
	startTime := time.Now()
	
	m.logger.Info("Calling tool on server", 
		Field{Key: "server", Value: serverName},
		Field{Key: "tool", Value: toolName})
	
	// Call the tool
	result, err := session.CallTool(ctx, toolName, args)
	duration := time.Since(startTime)
	
	if err != nil {
		m.logger.Error("Tool call failed", 
			Field{Key: "server", Value: serverName},
			Field{Key: "tool", Value: toolName},
			Field{Key: "duration", Value: duration.String()},
			Field{Key: "error", Value: err.Error()})
		
		return nil, NewMCPError(ErrorTypeProtocol, "TOOL_CALL_FAILED",
			fmt.Sprintf("Tool call failed for %s on server %s", toolName, serverName), err,
			map[string]any{
				"serverName": serverName,
				"toolName":   toolName,
				"duration":   duration,
			})
	}
	
	m.logger.Info("Tool call completed", 
		Field{Key: "server", Value: serverName},
		Field{Key: "tool", Value: toolName},
		Field{Key: "duration", Value: duration.String()})
	
	// Convert result to our ToolResult format
	toolResult := &ToolResult{
		Content:  convertToolContent(result.Content),
		IsError:  result.IsError,
		Metadata: make(map[string]any),
		Duration: duration,
	}
	
	// Add server and tool information to metadata
	toolResult.Metadata["serverName"] = serverName
	toolResult.Metadata["toolName"] = toolName
	toolResult.Metadata["originalName"] = toolName
	
	return toolResult, nil
}

// Start initializes all server connections
func (m *DefaultManager) Start(ctx context.Context) error {
	m.mutex.Lock()
	defer m.mutex.Unlock()
	
	if m.running {
		m.logger.Debug("Manager already started")
		return nil
	}
	
	if len(m.config.Servers) == 0 {
		return NewMCPError(ErrorTypeConfiguration, "NO_SERVERS_CONFIGURED",
			"No servers configured for management", nil, nil)
	}
	
	// Create sessions for all configured servers
	var errors []error
	connectedCount := 0
	
	for serverName, serverConfig := range m.config.Servers {
		if serverConfig.Disabled {
			m.logger.Debug("Skipping disabled server", Field{Key: "server", Value: serverName})
			continue
		}
		
		m.logger.Info("Starting server", Field{Key: "server", Value: serverName})
		
		_, err := m.sessionManager.CreateSession(serverName, serverConfig)
		if err != nil {
			m.logger.Error("Failed to start server", 
				Field{Key: "server", Value: serverName},
				Field{Key: "error", Value: err.Error()})
			errors = append(errors, fmt.Errorf("server %s: %w", serverName, err))
		} else {
			connectedCount++
			m.logger.Info("Successfully started server", Field{Key: "server", Value: serverName})
		}
	}
	
	if connectedCount == 0 {
		return NewMCPError(ErrorTypeConnection, "NO_SERVERS_STARTED",
			"Failed to start any servers", nil,
			map[string]any{"errors": errors, "serverCount": len(m.config.Servers)})
	}
	
	m.running = true
	m.logger.Info("Manager started", 
		Field{Key: "connectedServers", Value: connectedCount},
		Field{Key: "totalServers", Value: len(m.config.Servers)})
	
	if len(errors) > 0 {
		m.logger.Warn("Some servers failed to start", Field{Key: "errorCount", Value: len(errors)})
	}
	
	return nil
}

// Stop closes all connections and cleans up resources
func (m *DefaultManager) Stop() error {
	m.mutex.Lock()
	defer m.mutex.Unlock()
	
	if !m.running {
		m.logger.Debug("Manager already stopped")
		return nil
	}
	
	err := m.sessionManager.CloseAllSessions()
	m.running = false
	
	m.logger.Info("Manager stopped")
	
	if err != nil {
		return NewMCPError(ErrorTypeConnection, "STOP_FAILED",
			"Failed to stop cleanly", err, nil)
	}
	
	return nil
}

// GetServerStats returns statistics for all servers
func (m *DefaultManager) GetServerStats() map[string]SessionStats {
	m.mutex.RLock()
	defer m.mutex.RUnlock()
	
	return m.sessionManager.GetStats()
}

// IsRunning returns true if the manager is currently running
func (m *DefaultManager) IsRunning() bool {
	m.mutex.RLock()
	defer m.mutex.RUnlock()
	
	return m.running
}

// GetServerConfig returns the configuration for a specific server
func (m *DefaultManager) GetServerConfig(serverName string) (ServerConfig, error) {
	m.mutex.RLock()
	defer m.mutex.RUnlock()
	
	config, exists := m.config.Servers[serverName]
	if !exists {
		return ServerConfig{}, NewMCPError(ErrorTypeValidation, "SERVER_NOT_FOUND",
			fmt.Sprintf("Server '%s' not found", serverName), nil,
			map[string]any{"serverName": serverName})
	}
	
	return config, nil
}

// UpdateServerConfig updates the configuration for an existing server
func (m *DefaultManager) UpdateServerConfig(serverName string, config ServerConfig) error {
	m.mutex.Lock()
	defer m.mutex.Unlock()
	
	// Check if server exists
	if _, exists := m.config.Servers[serverName]; !exists {
		return NewMCPError(ErrorTypeValidation, "SERVER_NOT_FOUND",
			fmt.Sprintf("Server '%s' not found", serverName), nil,
			map[string]any{"serverName": serverName})
	}
	
	// Validate new configuration
	loader := NewConfigLoader(m.logger)
	tempConfig := &Config{
		Servers: map[string]ServerConfig{serverName: config},
		Global:  m.config.Global,  // Include existing global config
		Logging: m.config.Logging, // Include existing logging config
	}
	if err := loader.Validate(tempConfig); err != nil {
		return NewMCPError(ErrorTypeValidation, "INVALID_SERVER_CONFIG",
			fmt.Sprintf("Invalid configuration for server '%s'", serverName), err,
			map[string]any{"serverName": serverName})
	}
	
	// Close existing session if running
	if m.running {
		err := m.sessionManager.CloseSession(serverName)
		if err != nil {
			m.logger.Warn("Failed to close existing session during config update", 
				Field{Key: "server", Value: serverName},
				Field{Key: "error", Value: err.Error()})
		}
	}
	
	// Update configuration
	m.config.Servers[serverName] = config
	
	m.logger.Info("Updated server configuration", 
		Field{Key: "server", Value: serverName},
		Field{Key: "transport", Value: config.Transport})
	
	// Create new session if running and not disabled
	if m.running && !config.Disabled {
		_, err := m.sessionManager.CreateSession(serverName, config)
		if err != nil {
			return NewMCPError(ErrorTypeConnection, "SESSION_CREATION_FAILED",
				fmt.Sprintf("Failed to create session after config update for server '%s'", serverName), err,
				map[string]any{"serverName": serverName})
		}
		
		m.logger.Info("Created new session after config update", Field{Key: "server", Value: serverName})
	}
	
	return nil
}

// HealthCheck performs a health check on all managed servers
func (m *DefaultManager) HealthCheck(ctx context.Context) map[string]error {
	m.mutex.RLock()
	defer m.mutex.RUnlock()
	
	if !m.running {
		return map[string]error{
			"manager": NewMCPError(ErrorTypeConnection, "MANAGER_NOT_STARTED",
				"Manager is not started", nil, nil),
		}
	}
	
	return m.sessionManager.HealthCheck(ctx)
}