package mcpp

import (
	"os"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoadConfigFromFile(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		got, err, marshalErr := LoadConfigFromFile("testdata/valid_config.json")

		assert.NoError(t, err)
		assert.NoError(t, marshalErr)

		expect := Config{
			Servers: map[string]ServerConfig{
				"rubik": {
					Transport: "stdio",
					Command:   "rubik_mcp",
					Args:      []string{"--stdio"},
					Env: map[string]string{
						"CONFLUENCE_API_KEY": "TEST_KEY_VALUE",
					},
				},
				"chrome": {
					Transport: "stdio",
					Command:   "npx",
					Args:      []string{"-y", "chrome-devtools-mcp@latest", "--browserUrl", "http://127.0.0.1:9222"},
				},
			},
		}

		assert.Equal(t, expect, got)
	})

	t.Run("not valid", func(t *testing.T) {
		_, err, marshalErr := LoadConfigFromFile("testdata/not_valid.json")

		assert.NoError(t, err)
		assert.Error(t, marshalErr)
		assert.ErrorContains(t, marshalErr, "invalid server name")
	})
}

func TestConfigValidation(t *testing.T) {
	tests := []struct {
		name        string
		config      Config
		expectError bool
		errorCode   string
	}{
		{
			name: "valid config",
			config: Config{
				Servers: map[string]ServerConfig{
					"test": {
						Transport: "stdio",
						Command:   "test-command",
					},
				},
				Global: GlobalConfig{
					DefaultTimeout: 30 * time.Second,
					MaxSessions:    10,
				},
				Logging: LoggingConfig{
					Level:  "info",
					Format: "text",
					Output: "stderr",
				},
			},
			expectError: false,
		},
		{
			name: "empty servers",
			config: Config{
				Servers: map[string]ServerConfig{},
			},
			expectError: true,
			errorCode:   "empty_servers",
		},
		{
			name: "invalid server name with hyphen",
			config: Config{
				Servers: map[string]ServerConfig{
					"test-server": {
						Transport: "stdio",
						Command:   "test-command",
					},
				},
			},
			expectError: true,
			errorCode:   "invalid_server_name",
		},
		{
			name: "empty transport",
			config: Config{
				Servers: map[string]ServerConfig{
					"test": {
						Command: "test-command",
					},
				},
			},
			expectError: true,
			errorCode:   "empty_transport",
		},
		{
			name: "unsupported transport",
			config: Config{
				Servers: map[string]ServerConfig{
					"test": {
						Transport: "http",
						Command:   "test-command",
					},
				},
			},
			expectError: true,
			errorCode:   "unsupported_transport",
		},
		{
			name: "empty command",
			config: Config{
				Servers: map[string]ServerConfig{
					"test": {
						Transport: "stdio",
					},
				},
			},
			expectError: true,
			errorCode:   "empty_command",
		},
		{
			name: "invalid timeout",
			config: Config{
				Servers: map[string]ServerConfig{
					"test": {
						Transport: "stdio",
						Command:   "test-command",
						Timeout:   &[]time.Duration{-1 * time.Second}[0],
					},
				},
			},
			expectError: true,
			errorCode:   "invalid_timeout",
		},
		{
			name: "invalid log level",
			config: Config{
				Servers: map[string]ServerConfig{
					"test": {
						Transport: "stdio",
						Command:   "test-command",
					},
				},
				Logging: LoggingConfig{
					Level:  "invalid",
					Format: "text",
					Output: "stderr",
				},
			},
			expectError: true,
			errorCode:   "invalid_log_level",
		},
		{
			name: "invalid log format",
			config: Config{
				Servers: map[string]ServerConfig{
					"test": {
						Transport: "stdio",
						Command:   "test-command",
					},
				},
				Logging: LoggingConfig{
					Level:  "info",
					Format: "invalid",
					Output: "stderr",
				},
			},
			expectError: true,
			errorCode:   "invalid_log_format",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Apply defaults before validation
			tt.config.ApplyDefaults()
			
			err := tt.config.Validate()
			
			if tt.expectError {
				assert.Error(t, err)
				if tt.errorCode != "" {
					mcpErr, ok := err.(*MCPError)
					require.True(t, ok, "Expected MCPError")
					assert.Equal(t, tt.errorCode, mcpErr.Code)
				}
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestConfigLoader(t *testing.T) {
	logger := NewDefaultLogger()
	loader := NewConfigLoader(logger)

	t.Run("LoadFromFile", func(t *testing.T) {
		config, err := loader.LoadFromFile("testdata/valid_config.json")
		require.NoError(t, err)
		assert.NotNil(t, config)
		assert.Len(t, config.Servers, 2)
		assert.Contains(t, config.Servers, "rubik")
		assert.Contains(t, config.Servers, "chrome")
	})

	t.Run("LoadFromMap", func(t *testing.T) {
		data := map[string]any{
			"servers": map[string]any{
				"test": map[string]any{
					"transport": "stdio",
					"command":   "test-command",
					"args":      []string{"--test"},
				},
			},
			"global": map[string]any{
				"defaultTimeout": int64(45000000000), // 45 seconds in nanoseconds
				"maxSessions":    15,
				"healthCheck":    true,
			},
		}

		config, err := loader.LoadFromMap(data)
		require.NoError(t, err)
		assert.NotNil(t, config)
		assert.Len(t, config.Servers, 1)
		assert.Equal(t, 45*time.Second, config.Global.DefaultTimeout)
		assert.Equal(t, 15, config.Global.MaxSessions)
	})

	t.Run("SetDefaults", func(t *testing.T) {
		config := &Config{
			Servers: map[string]ServerConfig{
				"test": {
					Transport: "stdio",
					Command:   "test-command",
				},
			},
		}

		result := loader.SetDefaults(config)
		assert.NotNil(t, result)
		assert.Equal(t, 30*time.Second, result.Global.DefaultTimeout)
		assert.Equal(t, 10, result.Global.MaxSessions)
		assert.Equal(t, "info", result.Logging.Level)
		assert.Equal(t, "text", result.Logging.Format)
		assert.Equal(t, "stderr", result.Logging.Output)
	})

	t.Run("Validate", func(t *testing.T) {
		validConfig := &Config{
			Servers: map[string]ServerConfig{
				"test": {
					Transport: "stdio",
					Command:   "test-command",
				},
			},
		}
		validConfig.ApplyDefaults()

		err := loader.Validate(validConfig)
		assert.NoError(t, err)

		invalidConfig := &Config{
			Servers: map[string]ServerConfig{},
		}

		err = loader.Validate(invalidConfig)
		assert.Error(t, err)
	})
}

func TestConfigLoaderEnvironmentVariables(t *testing.T) {
	// Save original environment
	originalEnv := make(map[string]string)
	for _, env := range os.Environ() {
		parts := strings.SplitN(env, "=", 2)
		if len(parts) == 2 && strings.HasPrefix(parts[0], "MCPP_") {
			originalEnv[parts[0]] = parts[1]
		}
	}

	// Clean up environment variables after test
	defer func() {
		// Remove test environment variables
		for _, env := range os.Environ() {
			parts := strings.SplitN(env, "=", 2)
			if len(parts) == 2 && strings.HasPrefix(parts[0], "MCPP_") {
				os.Unsetenv(parts[0])
			}
		}
		// Restore original environment
		for key, value := range originalEnv {
			os.Setenv(key, value)
		}
	}()

	logger := NewDefaultLogger()
	loader := NewConfigLoader(logger)

	t.Run("LoadFromEnv - Global Config", func(t *testing.T) {
		// Set environment variables including a server to pass validation
		os.Setenv("MCPP_GLOBAL_DEFAULT_TIMEOUT", "45s")
		os.Setenv("MCPP_GLOBAL_MAX_SESSIONS", "15")
		os.Setenv("MCPP_GLOBAL_HEALTH_CHECK", "false")
		os.Setenv("MCPP_GLOBAL_LOG_LEVEL", "debug")
		os.Setenv("MCPP_SERVER_TESTGLOBAL_TRANSPORT", "stdio")
		os.Setenv("MCPP_SERVER_TESTGLOBAL_COMMAND", "test-command")

		config, err := loader.LoadFromEnv()
		require.NoError(t, err)
		assert.NotNil(t, config)
		assert.Equal(t, 45*time.Second, config.Global.DefaultTimeout)
		assert.Equal(t, 15, config.Global.MaxSessions)
		assert.False(t, config.Global.HealthCheck)
		assert.Equal(t, "debug", config.Global.LogLevel)
	})

	t.Run("LoadFromEnv - Logging Config", func(t *testing.T) {
		// Clean previous env vars
		for _, env := range os.Environ() {
			parts := strings.SplitN(env, "=", 2)
			if len(parts) == 2 && strings.HasPrefix(parts[0], "MCPP_") {
				os.Unsetenv(parts[0])
			}
		}

		os.Setenv("MCPP_LOGGING_LEVEL", "warn")
		os.Setenv("MCPP_LOGGING_FORMAT", "json")
		os.Setenv("MCPP_LOGGING_OUTPUT", "stdout")
		os.Setenv("MCPP_LOGGING_MAX_SIZE", "200")
		os.Setenv("MCPP_SERVER_TESTLOGGING_TRANSPORT", "stdio")
		os.Setenv("MCPP_SERVER_TESTLOGGING_COMMAND", "test-command")

		config, err := loader.LoadFromEnv()
		require.NoError(t, err)
		assert.NotNil(t, config)
		assert.Equal(t, "warn", config.Logging.Level)
		assert.Equal(t, "json", config.Logging.Format)
		assert.Equal(t, "stdout", config.Logging.Output)
		assert.Equal(t, 200, config.Logging.MaxSize)
	})

	t.Run("LoadFromEnv - Server Config", func(t *testing.T) {
		// Clean previous env vars
		for _, env := range os.Environ() {
			parts := strings.SplitN(env, "=", 2)
			if len(parts) == 2 && strings.HasPrefix(parts[0], "MCPP_") {
				os.Unsetenv(parts[0])
			}
		}

		os.Setenv("MCPP_SERVER_TESTSERVER_TRANSPORT", "stdio")
		os.Setenv("MCPP_SERVER_TESTSERVER_COMMAND", "test-command")
		os.Setenv("MCPP_SERVER_TESTSERVER_ARGS", "--arg1 --arg2")
		os.Setenv("MCPP_SERVER_TESTSERVER_TIMEOUT", "60s")
		os.Setenv("MCPP_SERVER_TESTSERVER_ENV_API_KEY", "test-key")
		os.Setenv("MCPP_SERVER_TESTSERVER_ENV_DEBUG", "true")

		config, err := loader.LoadFromEnv()
		require.NoError(t, err)
		assert.NotNil(t, config)
		assert.Len(t, config.Servers, 1)
		
		server, exists := config.Servers["testserver"]
		require.True(t, exists)
		assert.Equal(t, "stdio", server.Transport)
		assert.Equal(t, "test-command", server.Command)
		assert.Equal(t, []string{"--arg1", "--arg2"}, server.Args)
		assert.Equal(t, 60*time.Second, *server.Timeout)
		assert.Equal(t, "test-key", server.Env["API_KEY"])
		assert.Equal(t, "true", server.Env["DEBUG"])
	})
}

func TestConfigMerging(t *testing.T) {
	logger := NewDefaultLogger()
	loader := NewConfigLoader(logger)

	t.Run("MergeConfigs", func(t *testing.T) {
		config1 := &Config{
			Servers: map[string]ServerConfig{
				"server1": {
					Transport: "stdio",
					Command:   "command1",
				},
			},
			Global: GlobalConfig{
				DefaultTimeout: 30 * time.Second,
				MaxSessions:    10,
			},
		}

		config2 := &Config{
			Servers: map[string]ServerConfig{
				"server2": {
					Transport: "stdio",
					Command:   "command2",
				},
			},
			Global: GlobalConfig{
				DefaultTimeout: 45 * time.Second, // This should override config1
				MaxSessions:    15,               // This should override config1
			},
			Logging: LoggingConfig{
				Level: "debug",
			},
		}

		merged, err := loader.MergeConfigs(config1, config2)
		require.NoError(t, err)
		assert.NotNil(t, merged)

		// Should have both servers
		assert.Len(t, merged.Servers, 2)
		assert.Contains(t, merged.Servers, "server1")
		assert.Contains(t, merged.Servers, "server2")

		// Global config should be from config2 (later takes precedence)
		assert.Equal(t, 45*time.Second, merged.Global.DefaultTimeout)
		assert.Equal(t, 15, merged.Global.MaxSessions)

		// Logging config should be from config2
		assert.Equal(t, "debug", merged.Logging.Level)
	})
}

func TestLoadConfigWithPrecedence(t *testing.T) {
	// Save original environment
	originalEnv := make(map[string]string)
	for _, env := range os.Environ() {
		parts := strings.SplitN(env, "=", 2)
		if len(parts) == 2 && strings.HasPrefix(parts[0], "MCPP_") {
			originalEnv[parts[0]] = parts[1]
		}
	}

	// Clean up environment variables after test
	defer func() {
		// Remove test environment variables
		for _, env := range os.Environ() {
			parts := strings.SplitN(env, "=", 2)
			if len(parts) == 2 && strings.HasPrefix(parts[0], "MCPP_") {
				os.Unsetenv(parts[0])
			}
		}
		// Restore original environment
		for key, value := range originalEnv {
			os.Setenv(key, value)
		}
	}()

	logger := NewDefaultLogger()

	t.Run("File + Environment + Programmatic", func(t *testing.T) {
		// Set environment variables
		os.Setenv("MCPP_GLOBAL_MAX_SESSIONS", "20")
		os.Setenv("MCPP_LOGGING_LEVEL", "debug")
		// Add a server to make environment config valid
		os.Setenv("MCPP_SERVER_ENVTEST_TRANSPORT", "stdio")
		os.Setenv("MCPP_SERVER_ENVTEST_COMMAND", "env-test-command")

		// Programmatic config (highest precedence)
		programmaticConfig := &Config{
			Global: GlobalConfig{
				MaxSessions: 25, // This should override both file and env
			},
			Logging: LoggingConfig{
				Format: "json", // This should be added
			},
		}

		config, err := LoadConfigWithPrecedence("testdata/valid_config.json", true, programmaticConfig, logger)
		require.NoError(t, err)
		assert.NotNil(t, config)

		// Should have servers from file and environment
		assert.GreaterOrEqual(t, len(config.Servers), 2)
		assert.Contains(t, config.Servers, "rubik")
		assert.Contains(t, config.Servers, "chrome")

		// MaxSessions should be from programmatic config (highest precedence)
		assert.Equal(t, 25, config.Global.MaxSessions)

		// Log level should be from environment (medium precedence)
		assert.Equal(t, "debug", config.Logging.Level)

		// Log format should be from programmatic config
		assert.Equal(t, "json", config.Logging.Format)
	})

	t.Run("No sources - defaults", func(t *testing.T) {
		// Clean environment
		for _, env := range os.Environ() {
			parts := strings.SplitN(env, "=", 2)
			if len(parts) == 2 && strings.HasPrefix(parts[0], "MCPP_") {
				os.Unsetenv(parts[0])
			}
		}

		config, err := LoadConfigWithPrecedence("nonexistent.json", false, nil, logger)
		require.NoError(t, err)
		assert.NotNil(t, config)

		// Should be default config
		assert.Equal(t, 30*time.Second, config.Global.DefaultTimeout)
		assert.Equal(t, 10, config.Global.MaxSessions)
		assert.Equal(t, "info", config.Logging.Level)
	})
}
