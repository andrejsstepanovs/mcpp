package mcpp

import (
	"context"
)

// Client provides a high-level interface for interacting with MCP servers through a unified API.
//
// The Client interface is designed for applications that need to work with one or more MCP servers
// without requiring advanced server management capabilities. It handles connection pooling,
// tool namespacing, and error handling automatically.
//
// Tool names are automatically namespaced with their server name (e.g., "server-tool") to avoid
// conflicts when multiple servers provide tools with the same name.
//
// Example usage:
//
//	client, err := mcpp.NewClientFromFile("config.json", nil)
//	if err != nil {
//		log.Fatal(err)
//	}
//
//	ctx := context.Background()
//	if err := client.Connect(ctx); err != nil {
//		log.Fatal(err)
//	}
//	defer client.Disconnect()
//
//	tools, err := client.ListTools(ctx)
//	if err != nil {
//		log.Fatal(err)
//	}
//
//	result, err := client.CallTool(ctx, "server-echo", map[string]any{
//		"message": "Hello, MCP!",
//	})
type Client interface {
	// Connect establishes connections to all configured servers.
	//
	// This method initializes sessions for all enabled servers in the configuration.
	// It returns an error if no servers can be connected, but succeeds if at least
	// one server connects successfully. Individual server connection failures are
	// logged but don't prevent the method from succeeding.
	//
	// The context can be used to set a timeout for the connection process.
	Connect(ctx context.Context) error

	// Disconnect closes all server connections and cleans up resources.
	//
	// This method should be called when the client is no longer needed to ensure
	// proper cleanup of server processes and connections. It's safe to call multiple
	// times and will not return an error if already disconnected.
	Disconnect() error

	// ListTools returns all available tools from all connected servers.
	//
	// Tools are returned with namespaced names (server-tool format) to avoid conflicts.
	// Only tools from currently connected servers are included in the result.
	//
	// The context can be used to set a timeout for the tool discovery process.
	ListTools(ctx context.Context) ([]Tool, error)

	// CallTool executes a tool by name with the provided arguments.
	//
	// The tool name must be in the namespaced format (server-tool). The method
	// automatically routes the call to the appropriate server and returns the result
	// with timing information and metadata.
	//
	// Parameters:
	//   - ctx: Context for timeout and cancellation
	//   - name: Namespaced tool name (e.g., "server-echo")
	//   - args: Tool arguments as a map
	//
	// Returns a ToolResult containing the tool's output, error status, execution
	// duration, and metadata including server information.
	CallTool(ctx context.Context, name string, args map[string]any) (*ToolResult, error)

	// IsConnected returns true if at least one server connection is active.
	//
	// This method performs a quick check of connection status without making
	// network calls. For more detailed health information, use the Health method.
	IsConnected() bool

	// Health performs a health check on all connected servers.
	//
	// This method actively tests the connection to each server by attempting
	// to communicate with them. It returns an error if any server fails the
	// health check, with details about which servers failed.
	//
	// The context can be used to set a timeout for the health check process.
	Health(ctx context.Context) error
}

// Manager provides advanced multi-server management capabilities with runtime configuration.
//
// The Manager interface is designed for applications that need fine-grained control over
// MCP server lifecycle, including adding and removing servers at runtime, monitoring
// individual server statistics, and calling tools on specific servers.
//
// Unlike the Client interface, Manager allows explicit server targeting for tool calls
// and provides detailed server management operations.
//
// Example usage:
//
//	manager, err := mcpp.NewManagerFromFile("config.json", nil)
//	if err != nil {
//		log.Fatal(err)
//	}
//
//	ctx := context.Background()
//	if err := manager.Start(ctx); err != nil {
//		log.Fatal(err)
//	}
//	defer manager.Stop()
//
//	// Add server at runtime
//	err = manager.AddServer("new_server", mcpp.ServerConfig{
//		Transport: "stdio",
//		Command:   "python",
//		Args:      []string{"server.py"},
//	})
//
//	result, err := manager.CallTool(ctx, "new_server", "echo", args)
type Manager interface {
	// AddServer adds a new server configuration at runtime.
	//
	// This method validates the server configuration and, if the manager is running,
	// immediately creates a session for the new server. The server name must be unique
	// and cannot contain hyphens (used for tool namespacing).
	//
	// Parameters:
	//   - name: Unique server name (no hyphens allowed)
	//   - config: Server configuration including command, args, and options
	//
	// Returns an error if the server name already exists, the configuration is invalid,
	// or the session cannot be created (when manager is running).
	AddServer(name string, config ServerConfig) error

	// RemoveServer removes a server and closes its connection.
	//
	// This method closes any active session for the server and removes it from
	// the configuration. It's safe to call even if the server doesn't exist or
	// is already disconnected.
	//
	// Parameters:
	//   - name: Name of the server to remove
	//
	// Returns an error if the server is not found in the configuration.
	RemoveServer(name string) error

	// ListServers returns the names of all configured servers.
	//
	// This includes both connected and disconnected servers. Use GetServerStats
	// to get detailed information about connection status.
	ListServers() []string

	// ListAllTools returns tools from all servers with server information.
	//
	// Tools are returned with both namespaced names (server-tool) and original names
	// in the metadata. Only tools from currently connected servers are included.
	//
	// The context can be used to set a timeout for the tool discovery process.
	ListAllTools(ctx context.Context) ([]Tool, error)

	// CallTool executes a tool on a specific server.
	//
	// Unlike the Client interface, this method allows explicit server targeting
	// using separate server and tool name parameters.
	//
	// Parameters:
	//   - ctx: Context for timeout and cancellation
	//   - serverName: Name of the target server
	//   - toolName: Original tool name (not namespaced)
	//   - args: Tool arguments as a map
	//
	// Returns a ToolResult with execution details and server metadata.
	CallTool(ctx context.Context, serverName, toolName string, args map[string]any) (*ToolResult, error)

	// Start initializes all server connections.
	//
	// This method creates sessions for all enabled servers in the configuration.
	// It returns an error if no servers can be started, but succeeds if at least
	// one server starts successfully.
	//
	// The context can be used to set a timeout for the startup process.
	Start(ctx context.Context) error

	// Stop closes all connections and cleans up resources.
	//
	// This method should be called when the manager is no longer needed to ensure
	// proper cleanup of server processes and connections. It's safe to call multiple
	// times and will not return an error if already stopped.
	Stop() error

	// GetServerStats returns statistics for all servers.
	//
	// Returns a map of server names to their statistics, including connection status,
	// tool call counts, error counts, and performance metrics. This provides detailed
	// monitoring information for all managed servers.
	GetServerStats() map[string]SessionStats
}

// SessionManager handles the lifecycle of MCP server sessions with automatic pooling and health monitoring.
//
// SessionManager is responsible for creating, maintaining, and cleaning up connections to MCP servers.
// It provides session pooling to reuse connections efficiently and includes health monitoring to
// detect and handle connection failures.
//
// This interface is typically used internally by Client and Manager implementations, but can be
// used directly for custom session management scenarios.
type SessionManager interface {
	// GetSession returns an existing session or creates a new one if needed.
	//
	// This method implements session pooling by reusing existing connections when possible.
	// If no session exists for the server, it returns an error. Use CreateSession to
	// explicitly create new sessions.
	//
	// Parameters:
	//   - serverName: Name of the server to get a session for
	//
	// Returns the existing session or an error if no session exists.
	GetSession(serverName string) (Session, error)

	// CreateSession creates a new session for the specified server.
	//
	// This method starts a new MCP server process and establishes a session with it.
	// The session is automatically added to the session pool for reuse.
	//
	// Parameters:
	//   - serverName: Unique name for the server session
	//   - config: Server configuration including command, args, and options
	//
	// Returns the new session or an error if creation fails.
	CreateSession(serverName string, config ServerConfig) (Session, error)

	// CloseSession closes a specific server session and removes it from the pool.
	//
	// This method terminates the server process and cleans up all associated resources.
	// It's safe to call even if the session doesn't exist or is already closed.
	//
	// Parameters:
	//   - serverName: Name of the server session to close
	CloseSession(serverName string) error

	// CloseAllSessions closes all active sessions and cleans up resources.
	//
	// This method is typically called during shutdown to ensure proper cleanup.
	// It attempts to close all sessions gracefully and logs any errors encountered.
	CloseAllSessions() error

	// HealthCheck performs health checks on all sessions.
	//
	// This method tests the connection to each managed server by attempting to
	// communicate with them. It returns a map of server names to any errors
	// encountered during the health check.
	//
	// Parameters:
	//   - ctx: Context for timeout and cancellation
	//
	// Returns a map of server names to health check errors (empty map if all healthy).
	HealthCheck(ctx context.Context) map[string]error

	// GetStats returns statistics for all sessions.
	//
	// Provides detailed metrics for each managed session, including connection status,
	// tool call counts, error rates, and performance information.
	//
	// Returns a map of server names to their session statistics.
	GetStats() map[string]SessionStats
}

// Session represents an active connection to an MCP server with protocol-level operations.
//
// Session provides low-level access to MCP protocol operations for a single server connection.
// It handles the MCP handshake, tool discovery, and tool execution while maintaining
// connection state and statistics.
//
// Sessions are typically managed by a SessionManager and used internally by Client and Manager
// implementations. Direct use of Session is appropriate for custom protocol implementations
// or advanced use cases requiring fine-grained control.
type Session interface {
	// Initialize performs the MCP handshake and setup with the server.
	//
	// This method establishes the MCP protocol connection, exchanges capabilities,
	// and prepares the session for tool operations. It must be called before
	// any other operations on the session.
	//
	// Parameters:
	//   - ctx: Context for timeout and cancellation
	//
	// Returns an error if the handshake fails or times out.
	Initialize(ctx context.Context) error

	// ListTools returns available tools from this server.
	//
	// This method queries the server for its available tools and returns them
	// in the native MCP format. Tools are not namespaced at this level.
	//
	// Parameters:
	//   - ctx: Context for timeout and cancellation
	//
	// Returns a slice of MCPTool objects or an error if the query fails.
	ListTools(ctx context.Context) ([]MCPTool, error)

	// CallTool executes a tool on this server.
	//
	// This method sends a tool call request to the server and returns the raw
	// result. Tool names should be the original names (not namespaced).
	//
	// Parameters:
	//   - ctx: Context for timeout and cancellation
	//   - name: Original tool name (not namespaced)
	//   - args: Tool arguments as a map
	//
	// Returns the raw tool call result or an error if execution fails.
	CallTool(ctx context.Context, name string, args map[string]any) (*ToolCallResult, error)

	// IsAlive checks if the session is still active.
	//
	// This method performs a quick check of the session state without making
	// network calls. It returns false if the underlying process has terminated
	// or the connection has been closed.
	IsAlive() bool

	// Close terminates the session and cleans up resources.
	//
	// This method stops the server process, closes connections, and releases
	// any associated resources. It's safe to call multiple times.
	Close() error

	// Stats returns session statistics and performance metrics.
	//
	// Provides detailed information about the session including connection status,
	// tool call counts, error rates, latency metrics, and process information.
	Stats() SessionStats

	// ServerName returns the name of the server this session connects to.
	//
	// This is the same name used when creating the session and is used for
	// identification and logging purposes.
	ServerName() string
}

// ConfigLoader handles loading, validation, and merging of MCP configurations from various sources.
//
// ConfigLoader provides a flexible way to load MCP configurations from different sources
// including files, environment variables, and programmatic data structures. It includes
// validation and default value application to ensure configurations are complete and valid.
//
// Example usage:
//
//	loader := mcpp.NewConfigLoader(logger)
//	config, err := loader.LoadFromFile("config.json")
//	if err != nil {
//		log.Fatal(err)
//	}
//
//	if err := loader.Validate(config); err != nil {
//		log.Fatal("Invalid configuration:", err)
//	}
//
//	config = loader.SetDefaults(config)
type ConfigLoader interface {
	// LoadFromFile loads configuration from a JSON file.
	//
	// This method reads and parses a JSON configuration file, applying basic
	// validation during the parsing process. The file should contain a complete
	// MCP configuration structure.
	//
	// Parameters:
	//   - path: Path to the JSON configuration file
	//
	// Returns the parsed configuration or an error if loading fails.
	LoadFromFile(path string) (*Config, error)

	// LoadFromMap creates configuration from a map structure.
	//
	// This method converts a generic map structure into a typed configuration
	// object. Useful for loading configuration from external sources like
	// databases or APIs.
	//
	// Parameters:
	//   - data: Configuration data as a map structure
	//
	// Returns the converted configuration or an error if conversion fails.
	LoadFromMap(data map[string]any) (*Config, error)

	// LoadFromEnv loads configuration from environment variables.
	//
	// This method constructs a configuration by reading environment variables
	// with specific prefixes and patterns. Useful for containerized deployments
	// and cloud environments.
	//
	// Returns the environment-based configuration or an error if parsing fails.
	LoadFromEnv() (*Config, error)

	// MergeConfigs merges multiple configurations with precedence rules.
	//
	// This method combines multiple configuration objects, with later configurations
	// taking precedence over earlier ones. Useful for implementing configuration
	// layering (defaults, environment-specific, user overrides).
	//
	// Parameters:
	//   - configs: Configuration objects to merge (in precedence order)
	//
	// Returns the merged configuration or an error if merging fails.
	MergeConfigs(configs ...*Config) (*Config, error)

	// Validate checks if a configuration is valid and complete.
	//
	// This method performs comprehensive validation of the configuration structure,
	// checking for required fields, valid values, and logical consistency.
	//
	// Parameters:
	//   - config: Configuration to validate
	//
	// Returns an error describing any validation failures, or nil if valid.
	Validate(config *Config) error

	// SetDefaults applies default values to a configuration.
	//
	// This method fills in missing optional values with sensible defaults,
	// ensuring the configuration is complete and ready for use.
	//
	// Parameters:
	//   - config: Configuration to apply defaults to
	//
	// Returns the configuration with defaults applied (may modify the input).
	SetDefaults(config *Config) *Config
}

// Logger provides structured logging capabilities with multiple levels and contextual fields.
//
// Logger supports structured logging with key-value pairs, enabling better log analysis
// and monitoring. It provides standard log levels and the ability to create contextual
// loggers with pre-set fields.
//
// Example usage:
//
//	logger := mcpp.NewDefaultLogger()
//	logger.Info("Server connected", mcpp.Field{Key: "server", Value: "my_server"})
//
//	// Create contextual logger
//	serverLogger := logger.With(mcpp.Field{Key: "server", Value: "my_server"})
//	serverLogger.Debug("Tool call started", mcpp.Field{Key: "tool", Value: "echo"})
type Logger interface {
	// Debug logs debug-level messages with optional structured fields.
	//
	// Debug messages are typically used for detailed diagnostic information
	// that is only of interest when diagnosing problems.
	//
	// Parameters:
	//   - msg: The log message
	//   - fields: Optional structured fields for additional context
	Debug(msg string, fields ...Field)

	// Info logs info-level messages with optional structured fields.
	//
	// Info messages are used for general operational information about
	// the application's execution.
	//
	// Parameters:
	//   - msg: The log message
	//   - fields: Optional structured fields for additional context
	Info(msg string, fields ...Field)

	// Warn logs warning-level messages with optional structured fields.
	//
	// Warning messages indicate potentially harmful situations that
	// don't prevent the application from continuing.
	//
	// Parameters:
	//   - msg: The log message
	//   - fields: Optional structured fields for additional context
	Warn(msg string, fields ...Field)

	// Error logs error-level messages with optional structured fields.
	//
	// Error messages indicate error conditions that may still allow
	// the application to continue running.
	//
	// Parameters:
	//   - msg: The log message
	//   - fields: Optional structured fields for additional context
	Error(msg string, fields ...Field)

	// With returns a new logger with additional fields pre-set.
	//
	// This method creates a contextual logger that includes the specified
	// fields in all subsequent log messages. Useful for adding consistent
	// context like server names or request IDs.
	//
	// Parameters:
	//   - fields: Fields to include in all messages from the returned logger
	//
	// Returns a new logger instance with the fields pre-set.
	With(fields ...Field) Logger
}

// Field represents a structured logging field with a key-value pair.
//
// Fields are used to add structured context to log messages, enabling
// better filtering, searching, and analysis of logs.
//
// Example:
//
//	field := mcpp.Field{Key: "server", Value: "my_server"}
//	logger.Info("Connection established", field)
type Field struct {
	// Key is the field name/identifier
	Key string
	
	// Value is the field value (can be any type)
	Value interface{}
}