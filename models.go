package mcpp

import (
	"time"
)

// Tool represents an MCP tool with enhanced metadata and server information.
//
// Tool provides a unified representation of MCP tools that includes both the original
// tool information from the server and additional metadata about which server provides
// the tool. The Name field contains the namespaced tool name (server-tool format) for
// use with the Client interface.
type Tool struct {
	// Name is the namespaced tool name in "server-tool" format
	Name string `json:"name"`
	
	// ServerName is the name of the server that provides this tool
	ServerName string `json:"serverName"`
	
	// Description explains what the tool does
	Description string `json:"description"`
	
	// InputSchema defines the expected input parameters as a JSON schema
	InputSchema map[string]any `json:"inputSchema"`
	
	// Metadata contains additional tool information and server-specific data
	Metadata map[string]any `json:"metadata,omitempty"`
}

// ToolResult represents the result of a tool execution with timing and metadata information.
//
// ToolResult contains the output from a tool call along with execution metadata such as
// timing information, error status, and server details. This provides comprehensive
// information about the tool execution for monitoring and debugging purposes.
type ToolResult struct {
	// Content contains the tool's output content
	Content []ToolContent `json:"content"`
	
	// IsError indicates whether the tool execution resulted in an error
	IsError bool `json:"isError"`
	
	// Metadata contains additional information about the execution including server details
	Metadata map[string]any `json:"metadata,omitempty"`
	
	// Duration is the time taken to execute the tool
	Duration time.Duration `json:"duration"`
}

// SessionStats provides detailed statistics and health information about an MCP server session.
//
// SessionStats contains comprehensive metrics about a session's performance, connection status,
// and error history. This information is useful for monitoring, debugging, and making decisions
// about session health and performance.
type SessionStats struct {
	// ServerName is the name of the server this session connects to
	ServerName string `json:"serverName"`
	
	// Connected indicates whether the session is currently connected
	Connected bool `json:"connected"`
	
	// LastActivity is the timestamp of the last session activity
	LastActivity time.Time `json:"lastActivity"`
	
	// ConnectedAt is the timestamp when the session was established
	ConnectedAt time.Time `json:"connectedAt,omitempty"`
	
	// ToolCallCount is the total number of tool calls made through this session
	ToolCallCount int64 `json:"toolCallCount"`
	
	// ErrorCount is the total number of errors encountered
	ErrorCount int64 `json:"errorCount"`
	
	// AverageLatency is the average response time for tool calls
	AverageLatency time.Duration `json:"averageLatency"`
	
	// TotalLatency is the cumulative latency for all tool calls
	TotalLatency time.Duration `json:"totalLatency"`
	
	// LastError contains the most recent error message, if any
	LastError string `json:"lastError,omitempty"`
	
	// LastErrorAt is the timestamp of the most recent error
	LastErrorAt time.Time `json:"lastErrorAt,omitempty"`
	
	// ProcessID is the system process ID of the server process
	ProcessID int `json:"processId,omitempty"`
}

// HealthStatus represents the health status of a server or the entire system.
//
// HealthStatus provides detailed information about the health of MCP servers,
// including any errors encountered during health checks and performance metrics.
// This is used by health monitoring systems to track server availability and performance.
type HealthStatus struct {
	// Healthy indicates whether the server or system is healthy
	Healthy bool `json:"healthy"`
	
	// ServerName is the name of the server (empty for system-wide health)
	ServerName string `json:"serverName,omitempty"`
	
	// LastCheck is the timestamp of the last health check
	LastCheck time.Time `json:"lastCheck"`
	
	// Errors contains any errors encountered during the health check
	Errors []string `json:"errors,omitempty"`
	
	// Latency is the response time for the health check
	Latency time.Duration `json:"latency,omitempty"`
	
	// Details contains additional health check information
	Details map[string]any `json:"details,omitempty"`
}

// ConnectionInfo provides detailed information about a server connection and its configuration.
//
// ConnectionInfo contains both runtime connection status and the configuration used
// to establish the connection. This is useful for debugging connection issues and
// monitoring server processes.
type ConnectionInfo struct {
	// ServerName is the name of the server
	ServerName string `json:"serverName"`
	
	// Status indicates the current connection status
	Status ConnectionStatus `json:"status"`
	
	// ConnectedAt is the timestamp when the connection was established
	ConnectedAt time.Time `json:"connectedAt,omitempty"`
	
	// LastActivity is the timestamp of the last connection activity
	LastActivity time.Time `json:"lastActivity,omitempty"`
	
	// ProcessID is the system process ID of the server process
	ProcessID int `json:"processId,omitempty"`
	
	// Command is the command used to start the server
	Command string `json:"command"`
	
	// Args are the command line arguments passed to the server
	Args []string `json:"args,omitempty"`
	
	// Env contains environment variables set for the server process
	Env map[string]string `json:"env,omitempty"`
}

// ConnectionStatus represents the current status of a server connection.
//
// ConnectionStatus provides a standardized way to represent the various states
// a server connection can be in, from initial connection through error recovery.
type ConnectionStatus string

const (
	// ConnectionStatusDisconnected indicates no active connection to the server
	ConnectionStatusDisconnected ConnectionStatus = "disconnected"
	
	// ConnectionStatusConnecting indicates a connection attempt is in progress
	ConnectionStatusConnecting ConnectionStatus = "connecting"
	
	// ConnectionStatusConnected indicates an active, healthy connection
	ConnectionStatusConnected ConnectionStatus = "connected"
	
	// ConnectionStatusError indicates the connection is in an error state
	ConnectionStatusError ConnectionStatus = "error"
	
	// ConnectionStatusReconnecting indicates an automatic reconnection attempt is in progress
	ConnectionStatusReconnecting ConnectionStatus = "reconnecting"
)

// ToolCallMetrics provides metrics for tool call performance
type ToolCallMetrics struct {
	ToolName       string        `json:"toolName"`
	ServerName     string        `json:"serverName"`
	CallCount      int64         `json:"callCount"`
	SuccessCount   int64         `json:"successCount"`
	ErrorCount     int64         `json:"errorCount"`
	AverageLatency time.Duration `json:"averageLatency"`
	MinLatency     time.Duration `json:"minLatency"`
	MaxLatency     time.Duration `json:"maxLatency"`
	LastCall       time.Time     `json:"lastCall"`
	LastError      string        `json:"lastError,omitempty"`
}

// SystemStats provides overall system statistics
type SystemStats struct {
	ActiveSessions    int                        `json:"activeSessions"`
	TotalSessions     int                        `json:"totalSessions"`
	TotalToolCalls    int64                      `json:"totalToolCalls"`
	TotalErrors       int64                      `json:"totalErrors"`
	Uptime           time.Duration               `json:"uptime"`
	StartTime        time.Time                   `json:"startTime"`
	ServerStats      map[string]SessionStats     `json:"serverStats"`
	ToolMetrics      map[string]ToolCallMetrics  `json:"toolMetrics"`
}

// NewTool creates a new Tool from an MCPTool with server information and namespacing.
//
// This function converts a raw MCP tool definition into the enhanced Tool format
// used by the MCPP library, adding server context and preparing the input schema
// for use. The tool name is not automatically namespaced by this function.
//
// Parameters:
//   - mcpTool: The raw MCP tool definition from the server
//   - serverName: The name of the server providing this tool
//
// Returns a Tool instance with server information and processed schema.
func NewTool(mcpTool MCPTool, serverName string) Tool {
	inputSchema := make(map[string]any)
	if mcpTool.InputSchema != nil {
		if schema, ok := mcpTool.InputSchema.(map[string]any); ok {
			inputSchema = schema
		}
	}
	
	return Tool{
		Name:        mcpTool.Name,
		ServerName:  serverName,
		Description: mcpTool.Description,
		InputSchema: inputSchema,
		Metadata:    make(map[string]any),
	}
}

// NewToolResult creates a new ToolResult from an MCP ToolCallResult with timing information.
//
// This function converts a raw MCP tool call result into the enhanced ToolResult format
// used by the MCPP library, adding execution timing and preparing metadata for
// additional context information.
//
// Parameters:
//   - mcpResult: The raw MCP tool call result from the server
//   - duration: The time taken to execute the tool call
//
// Returns a ToolResult instance with timing information and initialized metadata.
func NewToolResult(mcpResult *ToolCallResult, duration time.Duration) *ToolResult {
	return &ToolResult{
		Content:  mcpResult.Content,
		IsError:  mcpResult.IsError,
		Duration: duration,
		Metadata: make(map[string]any),
	}
}

// NewSessionStats creates a new SessionStats instance
func NewSessionStats(serverName string) SessionStats {
	return SessionStats{
		ServerName:      serverName,
		Connected:       false,
		LastActivity:    time.Time{},
		ConnectedAt:     time.Time{},
		ToolCallCount:   0,
		ErrorCount:      0,
		AverageLatency:  0,
		TotalLatency:    0,
		LastError:       "",
		LastErrorAt:     time.Time{},
		ProcessID:       0,
	}
}

// UpdateLatency updates the latency statistics
func (s *SessionStats) UpdateLatency(duration time.Duration) {
	s.TotalLatency += duration
	s.ToolCallCount++
	s.AverageLatency = s.TotalLatency / time.Duration(s.ToolCallCount)
	s.LastActivity = time.Now()
}

// RecordError records an error occurrence
func (s *SessionStats) RecordError(err error) {
	s.ErrorCount++
	s.LastError = err.Error()
	s.LastErrorAt = time.Now()
	s.LastActivity = time.Now()
}

// MarkConnected marks the session as connected
func (s *SessionStats) MarkConnected(processID int) {
	s.Connected = true
	s.ConnectedAt = time.Now()
	s.LastActivity = time.Now()
	s.ProcessID = processID
}

// MarkDisconnected marks the session as disconnected
func (s *SessionStats) MarkDisconnected() {
	s.Connected = false
	s.ProcessID = 0
}

// IsHealthy returns true if the session appears healthy
func (s *SessionStats) IsHealthy() bool {
	if !s.Connected {
		return false
	}
	
	// Consider unhealthy if no activity for more than 5 minutes
	if time.Since(s.LastActivity) > 5*time.Minute {
		return false
	}
	
	// Consider unhealthy if error rate is too high (more than 50% errors)
	if s.ToolCallCount > 0 && float64(s.ErrorCount)/float64(s.ToolCallCount) > 0.5 {
		return false
	}
	
	return true
}

// NewHealthStatus creates a new HealthStatus instance
func NewHealthStatus(serverName string, healthy bool) HealthStatus {
	return HealthStatus{
		Healthy:    healthy,
		ServerName: serverName,
		LastCheck:  time.Now(),
		Errors:     make([]string, 0),
		Details:    make(map[string]any),
	}
}

// AddError adds an error to the health status
func (h *HealthStatus) AddError(err string) {
	h.Errors = append(h.Errors, err)
	h.Healthy = false
}

// NewConnectionInfo creates a new ConnectionInfo instance
func NewConnectionInfo(serverName string, config ServerConfig) ConnectionInfo {
	return ConnectionInfo{
		ServerName:   serverName,
		Status:       ConnectionStatusDisconnected,
		ConnectedAt:  time.Time{},
		LastActivity: time.Time{},
		ProcessID:    0,
		Command:      config.Command,
		Args:         config.Args,
		Env:          config.Env,
	}
}