package mcpp

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"
)

// Config represents the complete configuration for the MCPP library.
//
// Config contains all settings needed to configure MCP servers, global behavior,
// and logging. It can be loaded from JSON files, environment variables, or
// created programmatically.
//
// Example JSON structure:
//
//	{
//	  "servers": {
//	    "my_server": {
//	      "transport": "stdio",
//	      "command": "python",
//	      "args": ["server.py"]
//	    }
//	  },
//	  "global": {
//	    "defaultTimeout": "30s",
//	    "healthCheck": true
//	  },
//	  "logging": {
//	    "level": "info",
//	    "format": "text"
//	  }
//	}
type Config struct {
	// Servers contains the configuration for each MCP server
	Servers map[string]ServerConfig `json:"servers"`
	
	// Global contains settings that apply to all servers
	Global GlobalConfig `json:"global,omitempty"`
	
	// Logging contains logging configuration
	Logging LoggingConfig `json:"logging,omitempty"`
}

// ServerConfig defines the configuration for a single MCP server.
//
// ServerConfig contains all the information needed to start and communicate with
// an MCP server, including the command to execute, environment variables, and
// various operational settings like timeouts and retry policies.
type ServerConfig struct {
	// Transport specifies the communication mechanism (currently only "stdio" is supported)
	Transport string `json:"transport"`
	
	// URL is reserved for future HTTP/SSE transport support
	URL string `json:"url,omitempty"`
	
	// Description provides a human-readable description of the server
	Description string `json:"description,omitempty"`
	
	// Command is the executable command to start the MCP server
	Command string `json:"command"`
	
	// Args are command line arguments passed to the server command
	Args []string `json:"args,omitempty"`
	
	// Env contains environment variables to set for the server process
	Env map[string]string `json:"env,omitempty"`
	
	// EnvPrefix is used for environment variable lookup (reserved for future use)
	EnvPrefix string `json:"envPrefix,omitempty"`
	
	// Timeout overrides the global default timeout for this server
	Timeout *time.Duration `json:"timeout,omitempty"`
	
	// RetryPolicy defines retry behavior for this server (overrides global policy)
	RetryPolicy *RetryPolicy `json:"retryPolicy,omitempty"`
	
	// Disabled prevents this server from being started when true
	Disabled bool `json:"disabled,omitempty"`
	
	// HealthCheck overrides the global health check setting for this server
	HealthCheck *bool `json:"healthCheck,omitempty"`
	
	// MaxRetries overrides the retry policy max attempts for this server
	MaxRetries *int `json:"maxRetries,omitempty"`
	
	// WorkingDir specifies the working directory for command execution
	WorkingDir string `json:"workingDir,omitempty"`
}

// GlobalConfig contains global settings that apply to all servers and the overall system behavior.
//
// GlobalConfig defines system-wide defaults and operational parameters that affect
// all MCP servers and the library's behavior. Individual servers can override some
// of these settings in their ServerConfig.
type GlobalConfig struct {
	// DefaultTimeout is the default timeout for all operations (can be overridden per server)
	DefaultTimeout time.Duration `json:"defaultTimeout"`
	
	// MaxSessions limits the maximum number of concurrent server sessions
	MaxSessions int `json:"maxSessions"`
	
	// HealthCheck enables or disables health checking for all servers
	HealthCheck bool `json:"healthCheck"`
	
	// LogLevel sets the default logging level (deprecated, use Logging.Level instead)
	LogLevel string `json:"logLevel,omitempty"`
	
	// HealthCheckInterval specifies how often to perform automatic health checks
	HealthCheckInterval time.Duration `json:"healthCheckInterval,omitempty"`
	
	// SessionIdleTimeout specifies when to close idle sessions to free resources
	SessionIdleTimeout time.Duration `json:"sessionIdleTimeout,omitempty"`
	
	// EnableMetrics enables collection of performance and usage metrics
	EnableMetrics bool `json:"enableMetrics,omitempty"`
	
	// MetricsPort specifies the port for the metrics HTTP endpoint (0 to disable)
	MetricsPort int `json:"metricsPort,omitempty"`
}

// LoggingConfig defines logging behavior and output formatting.
//
// LoggingConfig controls how the MCPP library generates and outputs log messages,
// including log levels, formatting, output destinations, and log rotation settings
// for file-based logging.
type LoggingConfig struct {
	// Level sets the minimum log level ("debug", "info", "warn", "error")
	Level string `json:"level"`
	
	// Format specifies the log output format ("json" or "text")
	Format string `json:"format"`
	
	// Output specifies where to write logs ("stdout", "stderr", or file path)
	Output string `json:"output"`
	
	// MaxSize is the maximum log file size in MB before rotation (file output only)
	MaxSize int `json:"maxSize,omitempty"`
	
	// MaxBackups is the maximum number of backup log files to keep
	MaxBackups int `json:"maxBackups,omitempty"`
	
	// MaxAge is the maximum age of log files in days before deletion
	MaxAge int `json:"maxAge,omitempty"`
	
	// Compress enables compression of rotated log files
	Compress bool `json:"compress,omitempty"`
}

// RetryPolicy defines how to handle retries for failed operations.
//
// RetryPolicy configures automatic retry behavior for transient failures,
// including exponential backoff timing and which types of errors should
// trigger retry attempts.
type RetryPolicy struct {
	// MaxAttempts is the maximum number of retry attempts (including the initial attempt)
	MaxAttempts int `json:"maxAttempts"`
	
	// InitialDelay is the delay before the first retry attempt
	InitialDelay time.Duration `json:"initialDelay"`
	
	// MaxDelay is the maximum delay between retry attempts
	MaxDelay time.Duration `json:"maxDelay"`
	
	// BackoffFactor multiplies the delay after each failed attempt (exponential backoff)
	BackoffFactor float64 `json:"backoffFactor"`
	
	// RetryableErrors specifies which error types should trigger retry attempts
	RetryableErrors []ErrorType `json:"retryableErrors"`
}

// ClientConfig provides configuration for Client instances
type ClientConfig struct {
	Servers     map[string]ServerConfig
	Timeout     time.Duration
	RetryPolicy *RetryPolicy
	Logger      Logger
}

// LoadConfigFromFile loads configuration from a JSON file with basic validation.
//
// This function reads and parses a JSON configuration file, performing basic
// validation including server name format checking. It returns separate errors
// for file reading issues and JSON parsing/validation issues.
//
// Parameters:
//   - path: Path to the JSON configuration file
//
// Returns:
//   - Config: The parsed configuration (may be incomplete if errors occurred)
//   - error: File reading error (nil if file was read successfully)
//   - error: JSON parsing or validation error (nil if parsing succeeded)
//
// Deprecated: Use LoadConfigFromFileEnhanced for better error handling and validation.
func LoadConfigFromFile(path string) (Config, error, error) {
	var config Config

	fileContents, err := getFileContents(path)
	if err != nil {
		return Config{}, err, nil
	}

	err = json.Unmarshal([]byte(fileContents), &config)
	if err != nil {
		return Config{}, err, nil
	}

	for name := range config.Servers {
		if strings.Contains(name, "-") {
			return Config{}, nil, fmt.Errorf("invalid server name %q: cannot contain '-'", name)
		}
	}

	return config, nil, nil
}

func getFileContents(filename string) (string, error) {
	file, err := os.ReadFile(filename) // nolint:gosec
	if err != nil {
		return "", fmt.Errorf("failed to read file %q err: %v", filename, err)
	}
	return string(file), nil
}

// DefaultConfig returns a configuration with sensible defaults for all settings.
//
// This function creates a complete configuration with reasonable default values
// for all global and logging settings. The returned configuration has no servers
// configured and must be populated before use.
//
// Returns a Config instance with default values applied.
func DefaultConfig() *Config {
	return &Config{
		Servers: make(map[string]ServerConfig),
		Global: GlobalConfig{
			DefaultTimeout:      30 * time.Second,
			MaxSessions:         10,
			HealthCheck:         true,
			LogLevel:            "info",
			HealthCheckInterval: 30 * time.Second,
			SessionIdleTimeout:  5 * time.Minute,
			EnableMetrics:       false,
			MetricsPort:         0,
		},
		Logging: LoggingConfig{
			Level:      "info",
			Format:     "text",
			Output:     "stderr",
			MaxSize:    100,
			MaxBackups: 3,
			MaxAge:     28,
			Compress:   false,
		},
	}
}

// DefaultRetryPolicy returns a retry policy with sensible defaults for most use cases.
//
// The default policy includes exponential backoff with reasonable timing and
// retries for connection and timeout errors. This policy is automatically
// applied to servers that don't specify their own retry policy.
//
// Returns a RetryPolicy instance with default values.
func DefaultRetryPolicy() *RetryPolicy {
	return &RetryPolicy{
		MaxAttempts:   3,
		InitialDelay:  100 * time.Millisecond,
		MaxDelay:      5 * time.Second,
		BackoffFactor: 2.0,
		RetryableErrors: []ErrorType{
			ErrorTypeConnection,
			ErrorTypeTimeout,
		},
	}
}

// Validate checks if the configuration is valid
func (c *Config) Validate() error {
	if len(c.Servers) == 0 {
		return NewMCPError(ErrorTypeConfiguration, "empty_servers", "no servers configured", nil, nil)
	}

	for name, server := range c.Servers {
		if err := c.validateServerName(name); err != nil {
			return err
		}
		if err := c.validateServerConfig(name, server); err != nil {
			return err
		}
	}

	if err := c.validateGlobalConfig(); err != nil {
		return err
	}

	return c.validateLoggingConfig()
}

func (c *Config) validateServerName(name string) error {
	if name == "" {
		return NewMCPError(ErrorTypeConfiguration, "empty_server_name", "server name cannot be empty", nil, nil)
	}
	if strings.Contains(name, "-") {
		return NewMCPError(ErrorTypeConfiguration, "invalid_server_name", 
			fmt.Sprintf("server name %q cannot contain '-'", name), nil, 
			map[string]any{"server_name": name})
	}
	return nil
}

func (c *Config) validateServerConfig(name string, config ServerConfig) error {
	if config.Transport == "" {
		return NewMCPError(ErrorTypeConfiguration, "empty_transport", 
			fmt.Sprintf("server %q: transport cannot be empty", name), nil,
			map[string]any{"server_name": name})
	}

	if config.Transport != "stdio" {
		return NewMCPError(ErrorTypeConfiguration, "unsupported_transport", 
			fmt.Sprintf("server %q: unsupported transport %q", name, config.Transport), nil,
			map[string]any{"server_name": name, "transport": config.Transport})
	}

	if config.Command == "" {
		return NewMCPError(ErrorTypeConfiguration, "empty_command", 
			fmt.Sprintf("server %q: command cannot be empty", name), nil,
			map[string]any{"server_name": name})
	}

	if config.Timeout != nil && *config.Timeout <= 0 {
		return NewMCPError(ErrorTypeConfiguration, "invalid_timeout", 
			fmt.Sprintf("server %q: timeout must be positive", name), nil,
			map[string]any{"server_name": name, "timeout": *config.Timeout})
	}

	if config.MaxRetries != nil && *config.MaxRetries < 0 {
		return NewMCPError(ErrorTypeConfiguration, "invalid_max_retries", 
			fmt.Sprintf("server %q: max retries cannot be negative", name), nil,
			map[string]any{"server_name": name, "max_retries": *config.MaxRetries})
	}

	return nil
}

func (c *Config) validateGlobalConfig() error {
	if c.Global.DefaultTimeout <= 0 {
		return NewMCPError(ErrorTypeConfiguration, "invalid_default_timeout", 
			"global default timeout must be positive", nil,
			map[string]any{"timeout": c.Global.DefaultTimeout})
	}

	if c.Global.MaxSessions <= 0 {
		return NewMCPError(ErrorTypeConfiguration, "invalid_max_sessions", 
			"global max sessions must be positive", nil,
			map[string]any{"max_sessions": c.Global.MaxSessions})
	}

	if c.Global.HealthCheckInterval < 0 {
		return NewMCPError(ErrorTypeConfiguration, "invalid_health_check_interval", 
			"global health check interval cannot be negative", nil,
			map[string]any{"health_check_interval": c.Global.HealthCheckInterval})
	}

	if c.Global.SessionIdleTimeout < 0 {
		return NewMCPError(ErrorTypeConfiguration, "invalid_session_idle_timeout", 
			"global session idle timeout cannot be negative", nil,
			map[string]any{"session_idle_timeout": c.Global.SessionIdleTimeout})
	}

	if c.Global.MetricsPort < 0 || c.Global.MetricsPort > 65535 {
		return NewMCPError(ErrorTypeConfiguration, "invalid_metrics_port", 
			"global metrics port must be between 0 and 65535", nil,
			map[string]any{"metrics_port": c.Global.MetricsPort})
	}

	return nil
}

func (c *Config) validateLoggingConfig() error {
	validLevels := map[string]bool{
		"debug": true, "info": true, "warn": true, "error": true,
	}
	if !validLevels[c.Logging.Level] {
		return NewMCPError(ErrorTypeConfiguration, "invalid_log_level", 
			fmt.Sprintf("invalid log level %q", c.Logging.Level), nil,
			map[string]any{"log_level": c.Logging.Level})
	}

	validFormats := map[string]bool{
		"json": true, "text": true,
	}
	if !validFormats[c.Logging.Format] {
		return NewMCPError(ErrorTypeConfiguration, "invalid_log_format", 
			fmt.Sprintf("invalid log format %q", c.Logging.Format), nil,
			map[string]any{"log_format": c.Logging.Format})
	}

	if c.Logging.MaxSize < 0 {
		return NewMCPError(ErrorTypeConfiguration, "invalid_log_max_size", 
			"log max size cannot be negative", nil,
			map[string]any{"max_size": c.Logging.MaxSize})
	}

	if c.Logging.MaxBackups < 0 {
		return NewMCPError(ErrorTypeConfiguration, "invalid_log_max_backups", 
			"log max backups cannot be negative", nil,
			map[string]any{"max_backups": c.Logging.MaxBackups})
	}

	if c.Logging.MaxAge < 0 {
		return NewMCPError(ErrorTypeConfiguration, "invalid_log_max_age", 
			"log max age cannot be negative", nil,
			map[string]any{"max_age": c.Logging.MaxAge})
	}

	return nil
}

// ApplyDefaults fills in default values for missing configuration
func (c *Config) ApplyDefaults() {
	// Apply global defaults
	if c.Global.DefaultTimeout == 0 {
		c.Global.DefaultTimeout = 30 * time.Second
	}
	if c.Global.MaxSessions == 0 {
		c.Global.MaxSessions = 10
	}
	if c.Global.HealthCheckInterval == 0 {
		c.Global.HealthCheckInterval = 30 * time.Second
	}
	if c.Global.SessionIdleTimeout == 0 {
		c.Global.SessionIdleTimeout = 5 * time.Minute
	}

	// Apply logging defaults
	if c.Logging.Level == "" {
		c.Logging.Level = "info"
	}
	if c.Logging.Format == "" {
		c.Logging.Format = "text"
	}
	if c.Logging.Output == "" {
		c.Logging.Output = "stderr"
	}
	if c.Logging.MaxSize == 0 {
		c.Logging.MaxSize = 100 // 100MB default
	}
	if c.Logging.MaxBackups == 0 {
		c.Logging.MaxBackups = 3
	}
	if c.Logging.MaxAge == 0 {
		c.Logging.MaxAge = 28 // 28 days default
	}

	// Apply defaults to server configs
	for name, server := range c.Servers {
		if server.Timeout == nil {
			timeout := c.Global.DefaultTimeout
			server.Timeout = &timeout
		}
		if server.RetryPolicy == nil {
			server.RetryPolicy = DefaultRetryPolicy()
		}
		if server.HealthCheck == nil {
			healthCheck := c.Global.HealthCheck
			server.HealthCheck = &healthCheck
		}
		c.Servers[name] = server
	}
}

// LoadConfigFromFileEnhanced loads and validates configuration from a file with comprehensive error handling.
//
// This function provides enhanced configuration loading with automatic default
// application and comprehensive validation. It's the recommended way to load
// configuration files as it provides better error messages and ensures the
// configuration is complete and valid.
//
// Parameters:
//   - path: Path to the JSON configuration file
//
// Returns the loaded and validated configuration or a detailed error.
func LoadConfigFromFileEnhanced(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, NewMCPError(ErrorTypeConfiguration, "file_read_error", 
			fmt.Sprintf("failed to read config file %q", path), err,
			map[string]any{"file_path": path})
	}

	var config Config
	if err := json.Unmarshal(data, &config); err != nil {
		return nil, NewMCPError(ErrorTypeConfiguration, "json_parse_error", 
			fmt.Sprintf("failed to parse config file %q", path), err,
			map[string]any{"file_path": path})
	}

	// Apply defaults before validation
	config.ApplyDefaults()

	if err := config.Validate(); err != nil {
		return nil, err
	}

	return &config, nil
}

// LoadConfigFromMap creates configuration from a map structure with validation and defaults.
//
// This function converts a generic map structure (such as from JSON unmarshaling
// or external APIs) into a validated Config object. It applies defaults and
// performs comprehensive validation.
//
// Parameters:
//   - data: Configuration data as a map structure
//
// Returns the converted and validated configuration or an error.
func LoadConfigFromMap(data map[string]any) (*Config, error) {
	jsonData, err := json.Marshal(data)
	if err != nil {
		return nil, NewMCPError(ErrorTypeConfiguration, "map_marshal_error", 
			"failed to marshal configuration map", err, nil)
	}

	var config Config
	if err := json.Unmarshal(jsonData, &config); err != nil {
		return nil, NewMCPError(ErrorTypeConfiguration, "map_unmarshal_error", 
			"failed to unmarshal configuration map", err, nil)
	}

	config.ApplyDefaults()

	if err := config.Validate(); err != nil {
		return nil, err
	}

	return &config, nil
}
