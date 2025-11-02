package mcpp

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// DefaultClient implements the Client interface for single-server or multi-server usage
type DefaultClient struct {
	sessionManager SessionManager
	config         *Config
	logger         Logger
	mutex          sync.RWMutex
	connected      bool
}

// NewClient creates a new Client instance with the provided configuration
func NewClient(config *Config, logger Logger) *DefaultClient {
	if logger == nil {
		logger = NewDefaultLogger()
	}
	
	sessionManager := NewSessionManager(logger)
	
	return &DefaultClient{
		sessionManager: sessionManager,
		config:         config,
		logger:         logger,
		connected:      false,
	}
}

// NewClientFromFile creates a new Client instance by loading configuration from a file
func NewClientFromFile(configPath string, logger Logger) (*DefaultClient, error) {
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
	
	return NewClient(config, logger), nil
}

// Connect establishes connections to all configured servers
func (c *DefaultClient) Connect(ctx context.Context) error {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	
	if c.connected {
		c.logger.Debug("Client already connected")
		return nil
	}
	
	if len(c.config.Servers) == 0 {
		return NewMCPError(ErrorTypeConfiguration, "NO_SERVERS_CONFIGURED",
			"No servers configured for connection", nil, nil)
	}
	
	// Pre-create sessions for all configured servers
	var errors []error
	connectedCount := 0
	
	for serverName, serverConfig := range c.config.Servers {
		if serverConfig.Disabled {
			c.logger.Debug("Skipping disabled server", Field{Key: "server", Value: serverName})
			continue
		}
		
		c.logger.Info("Connecting to server", Field{Key: "server", Value: serverName})
		
		_, err := c.sessionManager.CreateSession(serverName, serverConfig)
		if err != nil {
			c.logger.Error("Failed to connect to server", 
				Field{Key: "server", Value: serverName},
				Field{Key: "error", Value: err.Error()})
			errors = append(errors, fmt.Errorf("server %s: %w", serverName, err))
		} else {
			connectedCount++
			c.logger.Info("Successfully connected to server", Field{Key: "server", Value: serverName})
		}
	}
	
	if connectedCount == 0 {
		return NewMCPError(ErrorTypeConnection, "NO_SERVERS_CONNECTED",
			"Failed to connect to any servers", nil,
			map[string]any{"errors": errors, "serverCount": len(c.config.Servers)})
	}
	
	c.connected = true
	c.logger.Info("Client connected", 
		Field{Key: "connectedServers", Value: connectedCount},
		Field{Key: "totalServers", Value: len(c.config.Servers)})
	
	if len(errors) > 0 {
		c.logger.Warn("Some servers failed to connect", Field{Key: "errorCount", Value: len(errors)})
	}
	
	return nil
}

// Disconnect closes all server connections
func (c *DefaultClient) Disconnect() error {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	
	if !c.connected {
		c.logger.Debug("Client already disconnected")
		return nil
	}
	
	err := c.sessionManager.CloseAllSessions()
	c.connected = false
	
	c.logger.Info("Client disconnected")
	
	if err != nil {
		return NewMCPError(ErrorTypeConnection, "DISCONNECT_FAILED",
			"Failed to disconnect cleanly", err, nil)
	}
	
	return nil
}

// ListTools returns all available tools from all connected servers
func (c *DefaultClient) ListTools(ctx context.Context) ([]Tool, error) {
	c.mutex.RLock()
	defer c.mutex.RUnlock()
	
	if !c.connected {
		return nil, NewMCPError(ErrorTypeConnection, "CLIENT_NOT_CONNECTED",
			"Client is not connected", nil, nil)
	}
	
	var allTools []Tool
	stats := c.sessionManager.GetStats()
	
	for serverName, serverStats := range stats {
		if !serverStats.Connected {
			c.logger.Warn("Skipping disconnected server", Field{Key: "server", Value: serverName})
			continue
		}
		
		session, err := c.sessionManager.GetSession(serverName)
		if err != nil {
			c.logger.Error("Failed to get session for server", 
				Field{Key: "server", Value: serverName},
				Field{Key: "error", Value: err.Error()})
			continue
		}
		
		mcpTools, err := session.ListTools(ctx)
		if err != nil {
			c.logger.Error("Failed to list tools from server", 
				Field{Key: "server", Value: serverName},
				Field{Key: "error", Value: err.Error()})
			continue
		}
		
		// Convert MCP tools to our Tool format
		for _, mcpTool := range mcpTools {
			tool := NewTool(mcpTool, serverName)
			tool.Name = fmt.Sprintf("%s-%s", serverName, mcpTool.Name)
			allTools = append(allTools, tool)
		}
	}
	
	c.logger.Debug("Listed tools", Field{Key: "toolCount", Value: len(allTools)})
	return allTools, nil
}

// CallTool executes a tool by name with the provided arguments
func (c *DefaultClient) CallTool(ctx context.Context, name string, args map[string]any) (*ToolResult, error) {
	c.mutex.RLock()
	defer c.mutex.RUnlock()
	
	if !c.connected {
		return nil, NewMCPError(ErrorTypeConnection, "CLIENT_NOT_CONNECTED",
			"Client is not connected", nil, nil)
	}
	
	// Parse tool name to extract server and tool components
	serverName, toolName, err := parseToolName(name)
	if err != nil {
		return nil, NewMCPError(ErrorTypeValidation, "INVALID_TOOL_NAME",
			fmt.Sprintf("Invalid tool name format: %s", name), err,
			map[string]any{"toolName": name})
	}
	
	// Get session for the server
	session, err := c.sessionManager.GetSession(serverName)
	if err != nil {
		return nil, NewMCPError(ErrorTypeConnection, "SESSION_NOT_FOUND",
			fmt.Sprintf("Failed to get session for server '%s'", serverName), err,
			map[string]any{"serverName": serverName, "toolName": toolName})
	}
	
	// Record start time for duration tracking
	startTime := time.Now()
	
	c.logger.Info("Calling tool", 
		Field{Key: "server", Value: serverName},
		Field{Key: "tool", Value: toolName})
	
	// Call the tool
	result, err := session.CallTool(ctx, toolName, args)
	duration := time.Since(startTime)
	
	if err != nil {
		c.logger.Error("Tool call failed", 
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
	
	c.logger.Info("Tool call completed", 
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
	
	// Add server information to metadata
	toolResult.Metadata["serverName"] = serverName
	toolResult.Metadata["toolName"] = toolName
	
	return toolResult, nil
}

// IsConnected returns true if at least one server connection is active
func (c *DefaultClient) IsConnected() bool {
	c.mutex.RLock()
	defer c.mutex.RUnlock()
	
	if !c.connected {
		return false
	}
	
	// Check if any sessions are actually connected
	stats := c.sessionManager.GetStats()
	for _, serverStats := range stats {
		if serverStats.Connected {
			return true
		}
	}
	
	return false
}

// Health performs a health check on all connected servers
func (c *DefaultClient) Health(ctx context.Context) error {
	c.mutex.RLock()
	defer c.mutex.RUnlock()
	
	if !c.connected {
		return NewMCPError(ErrorTypeConnection, "CLIENT_NOT_CONNECTED",
			"Client is not connected", nil, nil)
	}
	
	errors := c.sessionManager.HealthCheck(ctx)
	
	if len(errors) == 0 {
		c.logger.Debug("Health check passed for all servers")
		return nil
	}
	
	// Log individual server errors
	for serverName, err := range errors {
		c.logger.Error("Health check failed for server", 
			Field{Key: "server", Value: serverName},
			Field{Key: "error", Value: err.Error()})
	}
	
	return NewMCPError(ErrorTypeConnection, "HEALTH_CHECK_FAILED",
		fmt.Sprintf("Health check failed for %d servers", len(errors)), nil,
		map[string]any{"errors": errors, "failedServers": len(errors)})
}

// GetStats returns statistics for all servers (additional method not in interface)
func (c *DefaultClient) GetStats() map[string]SessionStats {
	c.mutex.RLock()
	defer c.mutex.RUnlock()
	
	return c.sessionManager.GetStats()
}

// convertToolContent converts MCP tool content to our ToolContent format
func convertToolContent(mcpContent []ToolContent) []ToolContent {
	// For now, assume the content is already in the right format
	// This might need adjustment based on the actual MCP tool content structure
	return mcpContent
}