package mcpp

import (
	"context"
	"fmt"
	"time"
)

// EnhancedSession wraps the existing StdioSession with enhanced error handling,
// context support, retry logic, and statistics tracking
type EnhancedSession struct {
	stdioSession *StdioSession
	serverName   string
	config       ServerConfig
	stats        SessionStats
	logger       Logger
	retryPolicy  *RetryPolicy
}

// Initialize performs the MCP handshake and setup with context support
func (es *EnhancedSession) Initialize(ctx context.Context) error {
	start := time.Now()
	
	es.logger.Debug("Initializing session")
	
	// Use retry logic for initialization
	var lastErr error
	for attempt := 1; attempt <= es.retryPolicy.MaxAttempts; attempt++ {
		// Try initialization
		_, err := es.stdioSession.Initialize()
		
		if err == nil {
			duration := time.Since(start)
			es.stats.UpdateLatency(duration)
			es.logger.Info("Session initialized successfully", 
				Field{Key: "duration", Value: duration},
				Field{Key: "attempt", Value: attempt})
			return nil
		}
		
		lastErr = err
		es.stats.RecordError(err)
		
		// Check if error is retryable
		if !es.isRetryableError(err) {
			es.logger.Error("Non-retryable error during initialization", 
				Field{Key: "error", Value: err.Error()},
				Field{Key: "attempt", Value: attempt})
			break
		}
		
		// Don't retry on last attempt
		if attempt == es.retryPolicy.MaxAttempts {
			break
		}
		
		// Calculate delay for next attempt
		delay := es.calculateDelay(attempt)
		es.logger.Warn("Initialization failed, retrying", 
			Field{Key: "error", Value: err.Error()},
			Field{Key: "attempt", Value: attempt},
			Field{Key: "delay", Value: delay})
		
		// Wait before retry, respecting context cancellation
		select {
		case <-ctx.Done():
			return NewMCPError(ErrorTypeTimeout, "CONTEXT_CANCELLED",
				"Context cancelled during initialization retry", ctx.Err(),
				map[string]any{"serverName": es.serverName, "attempt": attempt})
		case <-time.After(delay):
			// Continue to next attempt
		}
	}
	
	return NewMCPError(ErrorTypeProtocol, "INITIALIZATION_FAILED",
		fmt.Sprintf("Failed to initialize session after %d attempts", es.retryPolicy.MaxAttempts),
		lastErr, map[string]any{
			"serverName": es.serverName,
			"attempts":   es.retryPolicy.MaxAttempts,
		})
}

// ListTools returns available tools from this server with context support
func (es *EnhancedSession) ListTools(ctx context.Context) ([]MCPTool, error) {
	start := time.Now()
	
	es.logger.Debug("Listing tools")
	
	// Use retry logic for listing tools
	var lastErr error
	for attempt := 1; attempt <= es.retryPolicy.MaxAttempts; attempt++ {
		tools, err := es.stdioSession.ListTools()
		
		if err == nil {
			duration := time.Since(start)
			es.stats.UpdateLatency(duration)
			es.logger.Debug("Listed tools successfully", 
				Field{Key: "toolCount", Value: len(tools)},
				Field{Key: "duration", Value: duration})
			return tools, nil
		}
		
		lastErr = err
		es.stats.RecordError(err)
		
		// Check if error is retryable
		if !es.isRetryableError(err) {
			es.logger.Error("Non-retryable error listing tools", 
				Field{Key: "error", Value: err.Error()})
			break
		}
		
		// Don't retry on last attempt
		if attempt == es.retryPolicy.MaxAttempts {
			break
		}
		
		// Calculate delay for next attempt
		delay := es.calculateDelay(attempt)
		es.logger.Warn("List tools failed, retrying", 
			Field{Key: "error", Value: err.Error()},
			Field{Key: "attempt", Value: attempt},
			Field{Key: "delay", Value: delay})
		
		// Wait before retry, respecting context cancellation
		select {
		case <-ctx.Done():
			return nil, NewMCPError(ErrorTypeTimeout, "CONTEXT_CANCELLED",
				"Context cancelled during list tools retry", ctx.Err(),
				map[string]any{"serverName": es.serverName, "attempt": attempt})
		case <-time.After(delay):
			// Continue to next attempt
		}
	}
	
	return nil, NewMCPError(ErrorTypeProtocol, "LIST_TOOLS_FAILED",
		fmt.Sprintf("Failed to list tools after %d attempts", es.retryPolicy.MaxAttempts),
		lastErr, map[string]any{
			"serverName": es.serverName,
			"attempts":   es.retryPolicy.MaxAttempts,
		})
}

// CallTool executes a tool on this server with context support and retry logic
func (es *EnhancedSession) CallTool(ctx context.Context, name string, args map[string]any) (*ToolCallResult, error) {
	start := time.Now()
	
	es.logger.Debug("Calling tool", 
		Field{Key: "toolName", Value: name},
		Field{Key: "args", Value: args})
	
	// Use retry logic for tool calls
	var lastErr error
	for attempt := 1; attempt <= es.retryPolicy.MaxAttempts; attempt++ {
		result, err := es.stdioSession.CallTool(name, args)
		
		if err == nil {
			duration := time.Since(start)
			es.stats.UpdateLatency(duration)
			es.logger.Debug("Tool call successful", 
				Field{Key: "toolName", Value: name},
				Field{Key: "duration", Value: duration},
				Field{Key: "isError", Value: result.IsError})
			return result, nil
		}
		
		lastErr = err
		es.stats.RecordError(err)
		
		// Check if error is retryable
		if !es.isRetryableError(err) {
			es.logger.Error("Non-retryable error calling tool", 
				Field{Key: "toolName", Value: name},
				Field{Key: "error", Value: err.Error()})
			break
		}
		
		// Don't retry on last attempt
		if attempt == es.retryPolicy.MaxAttempts {
			break
		}
		
		// Calculate delay for next attempt
		delay := es.calculateDelay(attempt)
		es.logger.Warn("Tool call failed, retrying", 
			Field{Key: "toolName", Value: name},
			Field{Key: "error", Value: err.Error()},
			Field{Key: "attempt", Value: attempt},
			Field{Key: "delay", Value: delay})
		
		// Wait before retry, respecting context cancellation
		select {
		case <-ctx.Done():
			return nil, NewMCPError(ErrorTypeTimeout, "CONTEXT_CANCELLED",
				"Context cancelled during tool call retry", ctx.Err(),
				map[string]any{
					"serverName": es.serverName,
					"toolName":   name,
					"attempt":    attempt,
				})
		case <-time.After(delay):
			// Continue to next attempt
		}
	}
	
	return nil, NewMCPError(ErrorTypeProtocol, "TOOL_CALL_FAILED",
		fmt.Sprintf("Failed to call tool '%s' after %d attempts", name, es.retryPolicy.MaxAttempts),
		lastErr, map[string]any{
			"serverName": es.serverName,
			"toolName":   name,
			"attempts":   es.retryPolicy.MaxAttempts,
		})
}

// IsAlive checks if the session is still active
func (es *EnhancedSession) IsAlive() bool {
	return es.stdioSession.isAlive()
}

// Close terminates the session
func (es *EnhancedSession) Close() error {
	es.logger.Debug("Closing session")
	
	es.stdioSession.Close() // Close doesn't return error in current implementation
	
	es.stats.MarkDisconnected()
	es.logger.Info("Session closed successfully")
	return nil
}

// Stats returns session statistics
func (es *EnhancedSession) Stats() SessionStats {
	return es.stats
}

// ServerName returns the name of the server this session connects to
func (es *EnhancedSession) ServerName() string {
	return es.serverName
}

// isRetryableError checks if an error is retryable based on the retry policy
func (es *EnhancedSession) isRetryableError(err error) bool {
	if mcpErr, ok := err.(*MCPError); ok {
		for _, retryableType := range es.retryPolicy.RetryableErrors {
			if mcpErr.Type == retryableType {
				return true
			}
		}
		return false
	}
	
	// For non-MCP errors, assume they might be retryable
	// This is a conservative approach for backward compatibility
	return true
}

// calculateDelay calculates the delay for the next retry attempt
func (es *EnhancedSession) calculateDelay(attempt int) time.Duration {
	delay := es.retryPolicy.InitialDelay
	
	// Apply exponential backoff
	for i := 1; i < attempt; i++ {
		delay = time.Duration(float64(delay) * es.retryPolicy.BackoffFactor)
	}
	
	// Cap at maximum delay
	if delay > es.retryPolicy.MaxDelay {
		delay = es.retryPolicy.MaxDelay
	}
	
	return delay
}

// UpdateRetryPolicy updates the retry policy for this session
func (es *EnhancedSession) UpdateRetryPolicy(policy *RetryPolicy) {
	es.retryPolicy = policy
}

// GetConfig returns the server configuration for this session
func (es *EnhancedSession) GetConfig() ServerConfig {
	return es.config
}

// HealthCheck performs a health check on the session
func (es *EnhancedSession) HealthCheck(ctx context.Context) error {
	if !es.IsAlive() {
		return NewMCPError(ErrorTypeConnection, "SESSION_NOT_ALIVE",
			"Session is not alive", nil,
			map[string]any{"serverName": es.serverName})
	}
	
	// Try to list tools as a health check
	start := time.Now()
	_, err := es.ListTools(ctx)
	if err != nil {
		return NewMCPError(ErrorTypeConnection, "HEALTH_CHECK_FAILED",
			"Health check failed - unable to list tools", err,
			map[string]any{"serverName": es.serverName})
	}
	
	// Update stats with health check latency
	duration := time.Since(start)
	es.stats.LastActivity = time.Now()
	
	es.logger.Debug("Health check passed", 
		Field{Key: "duration", Value: duration})
	
	return nil
}

// Reconnect attempts to reconnect the session
func (es *EnhancedSession) Reconnect(ctx context.Context) error {
	es.logger.Info("Attempting to reconnect session")
	
	// Close existing connection
	es.stdioSession.Close() // Close doesn't return error in current implementation
	
	// Create new transport and session
	transport := NewStdioTransport(es.config)
	newSession, err := transport.startSession(ctx)
	if err != nil {
		es.stats.RecordError(err)
		return NewMCPError(ErrorTypeConnection, "RECONNECT_FAILED",
			"Failed to create new session during reconnect", err,
			map[string]any{"serverName": es.serverName})
	}
	
	// Replace the stdio session
	es.stdioSession = newSession
	
	// Re-initialize
	err = es.Initialize(ctx)
	if err != nil {
		es.stdioSession.Close() // Close doesn't return error in current implementation
		return NewMCPError(ErrorTypeProtocol, "RECONNECT_INIT_FAILED",
			"Failed to initialize session after reconnect", err,
			map[string]any{"serverName": es.serverName})
	}
	
	// Update stats
	if es.stdioSession.cmd != nil && es.stdioSession.cmd.Process != nil {
		es.stats.MarkConnected(es.stdioSession.cmd.Process.Pid)
	}
	
	es.logger.Info("Session reconnected successfully")
	return nil
}

// GetProcessInfo returns information about the underlying process
func (es *EnhancedSession) GetProcessInfo() (int, bool) {
	if es.stdioSession.cmd != nil && es.stdioSession.cmd.Process != nil {
		return es.stdioSession.cmd.Process.Pid, true
	}
	return 0, false
}