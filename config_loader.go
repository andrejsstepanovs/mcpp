package mcpp

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// configLoader implements the ConfigLoader interface
type configLoader struct {
	logger Logger
}

// NewConfigLoader creates a new ConfigLoader instance
func NewConfigLoader(logger Logger) ConfigLoader {
	if logger == nil {
		logger = NewDefaultLogger()
	}
	return &configLoader{
		logger: logger,
	}
}

// LoadFromFile loads configuration from a JSON file
func (c *configLoader) LoadFromFile(path string) (*Config, error) {
	c.logger.Debug("Loading configuration from file", F("path", path))
	
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, NewConfigurationError("file_read_error", 
			fmt.Sprintf("failed to read config file %q", path), err).
			WithContext("file_path", path)
	}
	
	var config Config
	if err := json.Unmarshal(data, &config); err != nil {
		return nil, NewConfigurationError("json_parse_error", 
			fmt.Sprintf("failed to parse config file %q", path), err).
			WithContext("file_path", path)
	}
	
	// Set defaults and validate
	config = *c.SetDefaults(&config)
	
	if err := c.Validate(&config); err != nil {
		return nil, err
	}
	
	c.logger.Info("Configuration loaded successfully", 
		F("path", path), 
		F("servers", len(config.Servers)))
	
	return &config, nil
}

// LoadFromMap creates configuration from a map structure
func (c *configLoader) LoadFromMap(data map[string]any) (*Config, error) {
	c.logger.Debug("Loading configuration from map")
	
	jsonData, err := json.Marshal(data)
	if err != nil {
		return nil, NewConfigurationError("map_marshal_error", 
			"failed to marshal configuration map", err)
	}
	
	var config Config
	if err := json.Unmarshal(jsonData, &config); err != nil {
		return nil, NewConfigurationError("map_unmarshal_error", 
			"failed to unmarshal configuration map", err)
	}
	
	// Set defaults and validate
	config = *c.SetDefaults(&config)
	
	if err := c.Validate(&config); err != nil {
		return nil, err
	}
	
	c.logger.Info("Configuration loaded successfully from map", 
		F("servers", len(config.Servers)))
	
	return &config, nil
}

// Validate checks if a configuration is valid
func (c *configLoader) Validate(config *Config) error {
	c.logger.Debug("Validating configuration")
	
	if config == nil {
		return NewConfigurationError("nil_config", "configuration cannot be nil", nil)
	}
	
	return config.Validate()
}

// SetDefaults applies default values to a configuration
func (c *configLoader) SetDefaults(config *Config) *Config {
	if config == nil {
		config = DefaultConfig()
	} else {
		// Create a copy to avoid modifying the original
		configCopy := *config
		config = &configCopy
	}
	
	config.ApplyDefaults()
	
	c.logger.Debug("Applied default values to configuration")
	
	return config
}

// LoadConfigFromDirectories searches for .mcp.json in multiple directories
// This maintains backward compatibility with the existing Load method
func LoadConfigFromDirectories(directories []string, logger Logger) (*Config, error) {
	if logger == nil {
		logger = NewDefaultLogger()
	}
	
	loader := NewConfigLoader(logger)
	
	for _, dir := range directories {
		configPath := fmt.Sprintf("%s/.mcp.json", dir)
		
		// Check if file exists
		if _, err := os.Stat(configPath); os.IsNotExist(err) {
			logger.Debug("Config file not found", F("path", configPath))
			continue
		}
		
		config, err := loader.LoadFromFile(configPath)
		if err != nil {
			logger.Warn("Failed to load config file", F("path", configPath), ErrorField(err))
			continue
		}
		
		logger.Info("Configuration loaded", F("path", configPath))
		return config, nil
	}
	
	logger.Warn("No configuration file found in directories", F("directories", directories))
	
	// Return default configuration if no file found
	defaultConfig := DefaultConfig()
	return loader.SetDefaults(defaultConfig), nil
}

// LoadFromEnv loads configuration from environment variables
// Environment variables follow the pattern: MCPP_<SECTION>_<KEY>
// For server-specific config: MCPP_SERVER_<SERVER_NAME>_<KEY>
func (c *configLoader) LoadFromEnv() (*Config, error) {
	c.logger.Debug("Loading configuration from environment variables")
	
	config := DefaultConfig()
	
	// Load global configuration
	if err := c.loadGlobalConfigFromEnv(&config.Global); err != nil {
		return nil, err
	}
	
	// Load logging configuration
	if err := c.loadLoggingConfigFromEnv(&config.Logging); err != nil {
		return nil, err
	}
	
	// Load server configurations
	if err := c.loadServerConfigsFromEnv(config.Servers); err != nil {
		return nil, err
	}
	
	// Apply defaults and validate
	config.ApplyDefaults()
	
	if err := c.Validate(config); err != nil {
		return nil, err
	}
	
	c.logger.Info("Configuration loaded successfully from environment variables")
	
	return config, nil
}

// loadGlobalConfigFromEnv loads global configuration from environment variables
func (c *configLoader) loadGlobalConfigFromEnv(global *GlobalConfig) error {
	if val := os.Getenv("MCPP_GLOBAL_DEFAULT_TIMEOUT"); val != "" {
		if duration, err := time.ParseDuration(val); err == nil {
			global.DefaultTimeout = duration
		} else {
			return NewConfigurationError("invalid_env_duration", 
				fmt.Sprintf("invalid duration format for MCPP_GLOBAL_DEFAULT_TIMEOUT: %s", val), err)
		}
	}
	
	if val := os.Getenv("MCPP_GLOBAL_MAX_SESSIONS"); val != "" {
		if maxSessions, err := strconv.Atoi(val); err == nil {
			global.MaxSessions = maxSessions
		} else {
			return NewConfigurationError("invalid_env_int", 
				fmt.Sprintf("invalid integer format for MCPP_GLOBAL_MAX_SESSIONS: %s", val), err)
		}
	}
	
	if val := os.Getenv("MCPP_GLOBAL_HEALTH_CHECK"); val != "" {
		if healthCheck, err := strconv.ParseBool(val); err == nil {
			global.HealthCheck = healthCheck
		} else {
			return NewConfigurationError("invalid_env_bool", 
				fmt.Sprintf("invalid boolean format for MCPP_GLOBAL_HEALTH_CHECK: %s", val), err)
		}
	}
	
	if val := os.Getenv("MCPP_GLOBAL_LOG_LEVEL"); val != "" {
		global.LogLevel = val
	}
	
	if val := os.Getenv("MCPP_GLOBAL_HEALTH_CHECK_INTERVAL"); val != "" {
		if duration, err := time.ParseDuration(val); err == nil {
			global.HealthCheckInterval = duration
		} else {
			return NewConfigurationError("invalid_env_duration", 
				fmt.Sprintf("invalid duration format for MCPP_GLOBAL_HEALTH_CHECK_INTERVAL: %s", val), err)
		}
	}
	
	if val := os.Getenv("MCPP_GLOBAL_SESSION_IDLE_TIMEOUT"); val != "" {
		if duration, err := time.ParseDuration(val); err == nil {
			global.SessionIdleTimeout = duration
		} else {
			return NewConfigurationError("invalid_env_duration", 
				fmt.Sprintf("invalid duration format for MCPP_GLOBAL_SESSION_IDLE_TIMEOUT: %s", val), err)
		}
	}
	
	if val := os.Getenv("MCPP_GLOBAL_ENABLE_METRICS"); val != "" {
		if enableMetrics, err := strconv.ParseBool(val); err == nil {
			global.EnableMetrics = enableMetrics
		} else {
			return NewConfigurationError("invalid_env_bool", 
				fmt.Sprintf("invalid boolean format for MCPP_GLOBAL_ENABLE_METRICS: %s", val), err)
		}
	}
	
	if val := os.Getenv("MCPP_GLOBAL_METRICS_PORT"); val != "" {
		if port, err := strconv.Atoi(val); err == nil {
			global.MetricsPort = port
		} else {
			return NewConfigurationError("invalid_env_int", 
				fmt.Sprintf("invalid integer format for MCPP_GLOBAL_METRICS_PORT: %s", val), err)
		}
	}
	
	return nil
}

// loadLoggingConfigFromEnv loads logging configuration from environment variables
func (c *configLoader) loadLoggingConfigFromEnv(logging *LoggingConfig) error {
	if val := os.Getenv("MCPP_LOGGING_LEVEL"); val != "" {
		logging.Level = val
	}
	
	if val := os.Getenv("MCPP_LOGGING_FORMAT"); val != "" {
		logging.Format = val
	}
	
	if val := os.Getenv("MCPP_LOGGING_OUTPUT"); val != "" {
		logging.Output = val
	}
	
	if val := os.Getenv("MCPP_LOGGING_MAX_SIZE"); val != "" {
		if maxSize, err := strconv.Atoi(val); err == nil {
			logging.MaxSize = maxSize
		} else {
			return NewConfigurationError("invalid_env_int", 
				fmt.Sprintf("invalid integer format for MCPP_LOGGING_MAX_SIZE: %s", val), err)
		}
	}
	
	if val := os.Getenv("MCPP_LOGGING_MAX_BACKUPS"); val != "" {
		if maxBackups, err := strconv.Atoi(val); err == nil {
			logging.MaxBackups = maxBackups
		} else {
			return NewConfigurationError("invalid_env_int", 
				fmt.Sprintf("invalid integer format for MCPP_LOGGING_MAX_BACKUPS: %s", val), err)
		}
	}
	
	if val := os.Getenv("MCPP_LOGGING_MAX_AGE"); val != "" {
		if maxAge, err := strconv.Atoi(val); err == nil {
			logging.MaxAge = maxAge
		} else {
			return NewConfigurationError("invalid_env_int", 
				fmt.Sprintf("invalid integer format for MCPP_LOGGING_MAX_AGE: %s", val), err)
		}
	}
	
	if val := os.Getenv("MCPP_LOGGING_COMPRESS"); val != "" {
		if compress, err := strconv.ParseBool(val); err == nil {
			logging.Compress = compress
		} else {
			return NewConfigurationError("invalid_env_bool", 
				fmt.Sprintf("invalid boolean format for MCPP_LOGGING_COMPRESS: %s", val), err)
		}
	}
	
	return nil
}

// loadServerConfigsFromEnv loads server configurations from environment variables
func (c *configLoader) loadServerConfigsFromEnv(servers map[string]ServerConfig) error {
	// Look for server definitions in environment variables
	// Pattern: MCPP_SERVER_<SERVER_NAME>_<FIELD>
	
	serverNames := make(map[string]bool)
	
	// First pass: identify all server names
	for _, env := range os.Environ() {
		parts := strings.SplitN(env, "=", 2)
		if len(parts) != 2 {
			continue
		}
		
		key := parts[0]
		if strings.HasPrefix(key, "MCPP_SERVER_") {
			keyParts := strings.Split(key, "_")
			if len(keyParts) >= 4 {
				serverName := strings.ToLower(keyParts[2])
				serverNames[serverName] = true
			}
		}
	}
	
	// Second pass: load configuration for each server
	for serverName := range serverNames {
		config := ServerConfig{}
		prefix := fmt.Sprintf("MCPP_SERVER_%s_", strings.ToUpper(serverName))
		
		if err := c.loadServerConfigFromEnv(prefix, &config); err != nil {
			return NewConfigurationError("server_env_load_error", 
				fmt.Sprintf("failed to load server %q from environment", serverName), err).
				WithContext("server_name", serverName)
		}
		
		// Only add server if it has required fields
		if config.Transport != "" && config.Command != "" {
			servers[serverName] = config
		}
	}
	
	return nil
}

// loadServerConfigFromEnv loads a single server configuration from environment variables
func (c *configLoader) loadServerConfigFromEnv(prefix string, config *ServerConfig) error {
	if val := os.Getenv(prefix + "TRANSPORT"); val != "" {
		config.Transport = val
	}
	
	if val := os.Getenv(prefix + "URL"); val != "" {
		config.URL = val
	}
	
	if val := os.Getenv(prefix + "DESCRIPTION"); val != "" {
		config.Description = val
	}
	
	if val := os.Getenv(prefix + "COMMAND"); val != "" {
		config.Command = val
	}
	
	if val := os.Getenv(prefix + "ARGS"); val != "" {
		config.Args = strings.Fields(val)
	}
	
	if val := os.Getenv(prefix + "ENV_PREFIX"); val != "" {
		config.EnvPrefix = val
	}
	
	if val := os.Getenv(prefix + "WORKING_DIR"); val != "" {
		config.WorkingDir = val
	}
	
	if val := os.Getenv(prefix + "TIMEOUT"); val != "" {
		if duration, err := time.ParseDuration(val); err == nil {
			config.Timeout = &duration
		} else {
			return NewConfigurationError("invalid_env_duration", 
				fmt.Sprintf("invalid duration format for %sTIMEOUT: %s", prefix, val), err)
		}
	}
	
	if val := os.Getenv(prefix + "DISABLED"); val != "" {
		if disabled, err := strconv.ParseBool(val); err == nil {
			config.Disabled = disabled
		} else {
			return NewConfigurationError("invalid_env_bool", 
				fmt.Sprintf("invalid boolean format for %sDISABLED: %s", prefix, val), err)
		}
	}
	
	if val := os.Getenv(prefix + "HEALTH_CHECK"); val != "" {
		if healthCheck, err := strconv.ParseBool(val); err == nil {
			config.HealthCheck = &healthCheck
		} else {
			return NewConfigurationError("invalid_env_bool", 
				fmt.Sprintf("invalid boolean format for %sHEALTH_CHECK: %s", prefix, val), err)
		}
	}
	
	if val := os.Getenv(prefix + "MAX_RETRIES"); val != "" {
		if maxRetries, err := strconv.Atoi(val); err == nil {
			config.MaxRetries = &maxRetries
		} else {
			return NewConfigurationError("invalid_env_int", 
				fmt.Sprintf("invalid integer format for %sMAX_RETRIES: %s", prefix, val), err)
		}
	}
	
	// Load environment variables for the server
	config.Env = make(map[string]string)
	envPrefix := prefix + "ENV_"
	for _, env := range os.Environ() {
		parts := strings.SplitN(env, "=", 2)
		if len(parts) != 2 {
			continue
		}
		
		key := parts[0]
		value := parts[1]
		
		if strings.HasPrefix(key, envPrefix) {
			envKey := strings.TrimPrefix(key, envPrefix)
			config.Env[envKey] = value
		}
	}
	
	return nil
}

// MergeConfigs merges multiple configurations with precedence (later configs override earlier ones)
func (c *configLoader) MergeConfigs(configs ...*Config) (*Config, error) {
	if len(configs) == 0 {
		return DefaultConfig(), nil
	}
	
	result := DefaultConfig()
	
	for _, config := range configs {
		if config == nil {
			continue
		}
		
		// Merge global config
		c.mergeGlobalConfig(&result.Global, &config.Global)
		
		// Merge logging config
		c.mergeLoggingConfig(&result.Logging, &config.Logging)
		
		// Merge server configs
		for name, serverConfig := range config.Servers {
			result.Servers[name] = serverConfig
		}
	}
	
	result.ApplyDefaults()
	
	if err := c.Validate(result); err != nil {
		return nil, err
	}
	
	return result, nil
}

// mergeGlobalConfig merges global configuration
func (c *configLoader) mergeGlobalConfig(dest, src *GlobalConfig) {
	if src.DefaultTimeout != 0 {
		dest.DefaultTimeout = src.DefaultTimeout
	}
	if src.MaxSessions != 0 {
		dest.MaxSessions = src.MaxSessions
	}
	if src.LogLevel != "" {
		dest.LogLevel = src.LogLevel
	}
	if src.HealthCheckInterval != 0 {
		dest.HealthCheckInterval = src.HealthCheckInterval
	}
	if src.SessionIdleTimeout != 0 {
		dest.SessionIdleTimeout = src.SessionIdleTimeout
	}
	if src.MetricsPort != 0 {
		dest.MetricsPort = src.MetricsPort
	}
	// Boolean fields are always merged
	dest.HealthCheck = src.HealthCheck
	dest.EnableMetrics = src.EnableMetrics
}

// mergeLoggingConfig merges logging configuration
func (c *configLoader) mergeLoggingConfig(dest, src *LoggingConfig) {
	if src.Level != "" {
		dest.Level = src.Level
	}
	if src.Format != "" {
		dest.Format = src.Format
	}
	if src.Output != "" {
		dest.Output = src.Output
	}
	if src.MaxSize != 0 {
		dest.MaxSize = src.MaxSize
	}
	if src.MaxBackups != 0 {
		dest.MaxBackups = src.MaxBackups
	}
	if src.MaxAge != 0 {
		dest.MaxAge = src.MaxAge
	}
	// Boolean field is always merged
	dest.Compress = src.Compress
}

// CreateExampleConfig creates an example configuration file
func CreateExampleConfig(path string) error {
	config := &Config{
		Servers: map[string]ServerConfig{
			"example": {
				Transport:   "stdio",
				Command:     "example-mcp-server",
				Args:        []string{"--stdio"},
				Description: "Example MCP server configuration",
				Env: map[string]string{
					"EXAMPLE_API_KEY": "your-api-key-here",
				},
			},
		},
		Global: GlobalConfig{
			DefaultTimeout: 30000000000, // 30 seconds in nanoseconds
			MaxSessions:    10,
			HealthCheck:    true,
			LogLevel:       "info",
		},
		Logging: LoggingConfig{
			Level:  "info",
			Format: "text",
			Output: "stderr",
		},
	}
	
	data, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return NewConfigurationError("marshal_error", 
			"failed to marshal example configuration", err)
	}
	
	if err := os.WriteFile(path, data, 0644); err != nil {
		return NewConfigurationError("write_error", 
			fmt.Sprintf("failed to write example config to %q", path), err).
			WithContext("file_path", path)
	}
	
	return nil
}

// LoadConfigWithPrecedence loads configuration from multiple sources with precedence
// Sources are checked in order: file -> environment -> programmatic
// Later sources override earlier ones
func LoadConfigWithPrecedence(filePath string, envConfig bool, programmaticConfig *Config, logger Logger) (*Config, error) {
	if logger == nil {
		logger = NewDefaultLogger()
	}
	
	loader := NewConfigLoader(logger)
	var configs []*Config
	
	// 1. Try to load from file (lowest precedence)
	if filePath != "" {
		if _, err := os.Stat(filePath); err == nil {
			if config, err := loader.LoadFromFile(filePath); err == nil {
				configs = append(configs, config)
				logger.Debug("Loaded configuration from file", F("path", filePath))
			} else {
				logger.Warn("Failed to load configuration from file", F("path", filePath), ErrorField(err))
			}
		}
	}
	
	// 2. Load from environment variables (medium precedence)
	if envConfig {
		if config, err := loader.LoadFromEnv(); err == nil {
			configs = append(configs, config)
			logger.Debug("Loaded configuration from environment variables")
		} else {
			logger.Warn("Failed to load configuration from environment", ErrorField(err))
		}
	}
	
	// 3. Apply programmatic configuration (highest precedence)
	if programmaticConfig != nil {
		configs = append(configs, programmaticConfig)
		logger.Debug("Applied programmatic configuration")
	}
	
	// If no configurations were loaded, return default
	if len(configs) == 0 {
		logger.Info("No configuration sources found, using defaults")
		return loader.SetDefaults(DefaultConfig()), nil
	}
	
	// Merge all configurations
	mergedConfig, err := loader.MergeConfigs(configs...)
	if err != nil {
		return nil, NewConfigurationError("merge_error", 
			"failed to merge configurations", err)
	}
	
	logger.Info("Configuration loaded and merged successfully", 
		F("sources", len(configs)), 
		F("servers", len(mergedConfig.Servers)))
	
	return mergedConfig, nil
}