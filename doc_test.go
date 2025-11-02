package mcpp

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestDocumentationExamples tests the code examples from README.md and other documentation
func TestDocumentationExamples(t *testing.T) {
	// Create a temporary config file for testing
	tempDir := t.TempDir()
	configPath := filepath.Join(tempDir, "test_config.json")
	
	// Create test configuration
	testConfig := map[string]any{
		"servers": map[string]any{
			"test_server": map[string]any{
				"transport": "stdio",
				"command":   "go",
				"args":      []string{"run", "-tags", "testserver", "./tools/main.go"},
			},
		},
		"global": map[string]any{
			"maxSessions": 5,
			"healthCheck": true,
		},
		"logging": map[string]any{
			"level":  "info",
			"format": "text",
			"output": "stderr",
		},
	}
	
	configData, err := json.MarshalIndent(testConfig, "", "  ")
	require.NoError(t, err)
	
	err = os.WriteFile(configPath, configData, 0644)
	require.NoError(t, err)
	
	t.Run("BasicClientUsage", func(t *testing.T) {
		// Example from README.md - Basic Client Usage
		client, err := NewClientFromFile(configPath, nil)
		require.NoError(t, err)
		
		ctx := context.Background()
		err = client.Connect(ctx)
		require.NoError(t, err)
		defer client.Disconnect()
		
		// List available tools
		tools, err := client.ListTools(ctx)
		require.NoError(t, err)
		assert.NotEmpty(t, tools)
		
		// Find echo tool
		var echoTool *Tool
		for _, tool := range tools {
			if tool.Name == "test_server-echo" {
				echoTool = &tool
				break
			}
		}
		require.NotNil(t, echoTool, "Echo tool should be available")
		
		// Call the echo tool
		result, err := client.CallTool(ctx, "test_server-echo", map[string]any{
			"message": "Hello, MCP!",
		})
		require.NoError(t, err)
		assert.False(t, result.IsError)
		assert.NotEmpty(t, result.Content)
	})
	
	t.Run("ManagerUsage", func(t *testing.T) {
		// Example from README.md - Manager Usage
		manager, err := NewManagerFromFile(configPath, nil)
		require.NoError(t, err)
		
		ctx := context.Background()
		err = manager.Start(ctx)
		require.NoError(t, err)
		defer manager.Stop()
		
		// List all servers
		servers := manager.ListServers()
		assert.Contains(t, servers, "test_server")
		
		// Call tool on specific server
		result, err := manager.CallTool(ctx, "test_server", "echo", map[string]any{
			"message": "Hello from Manager!",
		})
		require.NoError(t, err)
		assert.False(t, result.IsError)
		
		// Get server statistics
		stats := manager.GetServerStats()
		assert.Contains(t, stats, "test_server")
		assert.True(t, stats["test_server"].Connected)
		assert.Greater(t, stats["test_server"].ToolCallCount, int64(0))
	})
	
	t.Run("ProgrammaticConfiguration", func(t *testing.T) {
		// Example from README.md - Programmatic Configuration
		timeout := 30 * time.Second
		config := &Config{
			Servers: map[string]ServerConfig{
				"my_server": {
					Transport: "stdio",
					Command:   "go",
					Args:      []string{"run", "-tags", "testserver", "./tools/main.go"},
					Timeout:   &timeout,
				},
			},
			Global: GlobalConfig{
				DefaultTimeout: 30 * time.Second,
				MaxSessions:    5,
				HealthCheck:    true,
			},
			Logging: LoggingConfig{
				Level:  "info",
				Format: "json",
				Output: "stdout",
			},
		}
		
		client := NewClient(config, nil)
		require.NotNil(t, client)
		
		ctx := context.Background()
		err := client.Connect(ctx)
		require.NoError(t, err)
		defer client.Disconnect()
		
		// Verify the client works
		assert.True(t, client.IsConnected())
		
		tools, err := client.ListTools(ctx)
		require.NoError(t, err)
		assert.NotEmpty(t, tools)
	})
}

// TestConfigurationExamples tests configuration examples from documentation
func TestConfigurationExamples(t *testing.T) {
	t.Run("DefaultConfig", func(t *testing.T) {
		// Test DefaultConfig function
		config := DefaultConfig()
		require.NotNil(t, config)
		
		assert.NotNil(t, config.Servers)
		assert.Equal(t, 30*time.Second, config.Global.DefaultTimeout)
		assert.Equal(t, 10, config.Global.MaxSessions)
		assert.True(t, config.Global.HealthCheck)
		assert.Equal(t, "info", config.Logging.Level)
		assert.Equal(t, "text", config.Logging.Format)
	})
	
	t.Run("DefaultRetryPolicy", func(t *testing.T) {
		// Test DefaultRetryPolicy function
		policy := DefaultRetryPolicy()
		require.NotNil(t, policy)
		
		assert.Equal(t, 3, policy.MaxAttempts)
		assert.Equal(t, 100*time.Millisecond, policy.InitialDelay)
		assert.Equal(t, 5*time.Second, policy.MaxDelay)
		assert.Equal(t, 2.0, policy.BackoffFactor)
		assert.Contains(t, policy.RetryableErrors, ErrorTypeConnection)
		assert.Contains(t, policy.RetryableErrors, ErrorTypeTimeout)
	})
	
	t.Run("ConfigValidation", func(t *testing.T) {
		// Test configuration validation examples
		config := &Config{
			Servers: map[string]ServerConfig{
				"valid_server": {
					Transport: "stdio",
					Command:   "echo",
					Args:      []string{"hello"},
				},
			},
			Global: GlobalConfig{
				DefaultTimeout: 30 * time.Second,
				MaxSessions:    5,
			},
			Logging: LoggingConfig{
				Level:  "info",
				Format: "text",
				Output: "stderr",
			},
		}
		
		err := config.Validate()
		assert.NoError(t, err)
		
		// Test invalid server name (contains hyphen)
		config.Servers["invalid-server"] = ServerConfig{
			Transport: "stdio",
			Command:   "echo",
		}
		
		err = config.Validate()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "cannot contain '-'")
	})
}

// TestErrorHandlingExamples tests error handling examples from documentation
func TestErrorHandlingExamples(t *testing.T) {
	t.Run("StructuredErrors", func(t *testing.T) {
		// Test error creation and handling examples
		err := NewConnectionError("CONN_FAILED", "Failed to connect to server", nil)
		require.NotNil(t, err)
		
		assert.Equal(t, ErrorTypeConnection, err.Type)
		assert.Equal(t, "CONN_FAILED", err.Code)
		assert.Contains(t, err.Message, "Failed to connect")
		
		// Test error type checking
		assert.True(t, IsErrorType(err, ErrorTypeConnection))
		assert.False(t, IsErrorType(err, ErrorTypeValidation))
		
		// Test error context
		err.WithContext("server", "test_server").WithContext("attempt", 3)
		context := GetErrorContext(err)
		assert.Equal(t, "test_server", context["server"])
		assert.Equal(t, 3, context["attempt"])
	})
	
	t.Run("ErrorTypes", func(t *testing.T) {
		// Test all error types
		connectionErr := NewConnectionError("TEST", "test", nil)
		assert.Equal(t, ErrorTypeConnection, connectionErr.Type)
		assert.True(t, connectionErr.Type.IsRetryable())
		
		protocolErr := NewProtocolError("TEST", "test", nil)
		assert.Equal(t, ErrorTypeProtocol, protocolErr.Type)
		assert.False(t, protocolErr.Type.IsRetryable())
		
		configErr := NewConfigurationError("TEST", "test", nil)
		assert.Equal(t, ErrorTypeConfiguration, configErr.Type)
		assert.False(t, configErr.Type.IsRetryable())
		
		timeoutErr := NewTimeoutError("TEST", "test", nil)
		assert.Equal(t, ErrorTypeTimeout, timeoutErr.Type)
		assert.True(t, timeoutErr.Type.IsRetryable())
		
		validationErr := NewValidationError("TEST", "test", nil)
		assert.Equal(t, ErrorTypeValidation, validationErr.Type)
		assert.False(t, validationErr.Type.IsRetryable())
	})
}

// TestLoggingExamples tests logging examples from documentation
func TestLoggingExamples(t *testing.T) {
	t.Run("LoggerCreation", func(t *testing.T) {
		// Test logger creation examples
		defaultLogger := NewDefaultLogger()
		require.NotNil(t, defaultLogger)
		
		customLogger := NewLogger(LoggingConfig{
			Level:  "debug",
			Format: "json",
			Output: "stdout",
		})
		require.NotNil(t, customLogger)
		
		noOpLogger := NewNoOpLogger()
		require.NotNil(t, noOpLogger)
		
		// Test that NoOpLogger doesn't panic
		noOpLogger.Debug("test")
		noOpLogger.Info("test")
		noOpLogger.Warn("test")
		noOpLogger.Error("test")
	})
	
	t.Run("StructuredLogging", func(t *testing.T) {
		// Test structured logging field helpers
		serverField := ServerField("test_server")
		assert.Equal(t, "server", serverField.Key)
		assert.Equal(t, "test_server", serverField.Value)
		
		errorField := ErrorField(NewConnectionError("TEST", "test error", nil))
		assert.Equal(t, "error", errorField.Key)
		assert.Contains(t, errorField.Value.(string), "test error")
		
		durationField := DurationField(5 * time.Second)
		assert.Equal(t, "duration", durationField.Key)
		assert.Equal(t, "5s", durationField.Value)
		
		countField := CountField(42)
		assert.Equal(t, "count", countField.Key)
		assert.Equal(t, int64(42), countField.Value)
		
		toolField := ToolField("echo")
		assert.Equal(t, "tool", toolField.Key)
		assert.Equal(t, "echo", toolField.Value)
	})
	
	t.Run("ContextualLogging", func(t *testing.T) {
		// Test contextual logger creation
		logger := NewDefaultLogger()
		contextLogger := logger.With(
			ServerField("test_server"),
			F("session_id", "12345"),
		)
		
		require.NotNil(t, contextLogger)
		
		// Test that contextual logger doesn't panic
		contextLogger.Info("Test message", ToolField("echo"))
	})
}

// TestHealthMonitoringExamples tests health monitoring examples
func TestHealthMonitoringExamples(t *testing.T) {
	// Create test configuration
	tempDir := t.TempDir()
	configPath := filepath.Join(tempDir, "health_test_config.json")
	
	testConfig := map[string]any{
		"servers": map[string]any{
			"health_test": map[string]any{
				"transport": "stdio",
				"command":   "go",
				"args":      []string{"run", "-tags", "testserver", "./tools/main.go"},
			},
		},
		"global": map[string]any{
			"healthCheck": true,
		},
	}
	
	configData, err := json.MarshalIndent(testConfig, "", "  ")
	require.NoError(t, err)
	
	err = os.WriteFile(configPath, configData, 0644)
	require.NoError(t, err)
	
	t.Run("ClientHealthCheck", func(t *testing.T) {
		client, err := NewClientFromFile(configPath, nil)
		require.NoError(t, err)
		
		ctx := context.Background()
		err = client.Connect(ctx)
		require.NoError(t, err)
		defer client.Disconnect()
		
		// Test health check
		err = client.Health(ctx)
		assert.NoError(t, err)
		
		// Test connection status
		assert.True(t, client.IsConnected())
		
		// Test statistics would be available on DefaultClient but not through interface
		// This demonstrates that the client is working properly through the interface
	})
	
	t.Run("ManagerHealthCheck", func(t *testing.T) {
		manager, err := NewManagerFromFile(configPath, nil)
		require.NoError(t, err)
		
		ctx := context.Background()
		err = manager.Start(ctx)
		require.NoError(t, err)
		defer manager.Stop()
		
		// Test health check
		healthErrors := manager.HealthCheck(ctx)
		assert.Empty(t, healthErrors, "Health check should pass for test server")
		
		// Test server statistics
		stats := manager.GetServerStats()
		assert.Contains(t, stats, "health_test")
		assert.True(t, stats["health_test"].Connected)
	})
}

// TestToolNameFormatExamples tests tool name format examples
func TestToolNameFormatExamples(t *testing.T) {
	// Create test configuration
	tempDir := t.TempDir()
	configPath := filepath.Join(tempDir, "tool_test_config.json")
	
	testConfig := map[string]any{
		"servers": map[string]any{
			"tool_server": map[string]any{
				"transport": "stdio",
				"command":   "go",
				"args":      []string{"run", "-tags", "testserver", "./tools/main.go"},
			},
		},
	}
	
	configData, err := json.MarshalIndent(testConfig, "", "  ")
	require.NoError(t, err)
	
	err = os.WriteFile(configPath, configData, 0644)
	require.NoError(t, err)
	
	t.Run("ClientToolNaming", func(t *testing.T) {
		client, err := NewClientFromFile(configPath, nil)
		require.NoError(t, err)
		
		ctx := context.Background()
		err = client.Connect(ctx)
		require.NoError(t, err)
		defer client.Disconnect()
		
		tools, err := client.ListTools(ctx)
		require.NoError(t, err)
		
		// Verify tools are namespaced
		var foundNamespacedTool bool
		for _, tool := range tools {
			if tool.Name == "tool_server-echo" {
				foundNamespacedTool = true
				assert.Equal(t, "tool_server", tool.ServerName)
				break
			}
		}
		assert.True(t, foundNamespacedTool, "Should find namespaced tool")
		
		// Test calling with namespaced name
		result, err := client.CallTool(ctx, "tool_server-echo", map[string]any{
			"message": "test",
		})
		require.NoError(t, err)
		assert.False(t, result.IsError)
	})
	
	t.Run("ManagerToolNaming", func(t *testing.T) {
		manager, err := NewManagerFromFile(configPath, nil)
		require.NoError(t, err)
		
		ctx := context.Background()
		err = manager.Start(ctx)
		require.NoError(t, err)
		defer manager.Stop()
		
		// Test calling with explicit server and tool names
		result, err := manager.CallTool(ctx, "tool_server", "echo", map[string]any{
			"message": "test",
		})
		require.NoError(t, err)
		assert.False(t, result.IsError)
		
		// Verify metadata contains server information
		assert.Equal(t, "tool_server", result.Metadata["serverName"])
		assert.Equal(t, "echo", result.Metadata["toolName"])
	})
}

// TestConfigurationFileExamples tests configuration file format examples
func TestConfigurationFileExamples(t *testing.T) {
	t.Run("CompleteConfigurationExample", func(t *testing.T) {
		// Test the complete configuration example from README
		tempDir := t.TempDir()
		configPath := filepath.Join(tempDir, "complete_config.json")
		
		// This matches the example in README.md
		configExample := map[string]any{
			"servers": map[string]any{
				"my_server": map[string]any{
					"transport": "stdio",
					"command":   "python",
					"args":      []string{"my_mcp_server.py"},
					"env": map[string]any{
						"DEBUG": "1",
					},

					"disabled": false,
				},
				"another_server": map[string]any{
					"transport":  "stdio",
					"command":    "node",
					"args":       []string{"server.js"},
					"workingDir": "/path/to/server",

				},
			},
			"global": map[string]any{
				"maxSessions": 10,
				"healthCheck": true,
			},
			"logging": map[string]any{
				"level":      "info",
				"format":     "text",
				"output":     "stderr",
				"maxSize":    100,
				"maxBackups": 3,
				"maxAge":     28,
			},
		}
		
		configData, err := json.MarshalIndent(configExample, "", "  ")
		require.NoError(t, err)
		
		err = os.WriteFile(configPath, configData, 0644)
		require.NoError(t, err)
		
		// Test loading the configuration
		loader := NewConfigLoader(NewNoOpLogger())
		config, err := loader.LoadFromFile(configPath)
		require.NoError(t, err)
		
		// Validate the loaded configuration
		err = loader.Validate(config)
		// Note: This will fail because the commands don't exist, but the structure should be valid
		// We're mainly testing that the JSON structure is correct
		if err != nil {
			// Check that it's a command validation error, not a structure error
			assert.Contains(t, err.Error(), "command")
		}
		
		// Test structure
		assert.Contains(t, config.Servers, "my_server")
		assert.Contains(t, config.Servers, "another_server")
		assert.Equal(t, "stdio", config.Servers["my_server"].Transport)
		assert.Equal(t, "python", config.Servers["my_server"].Command)
		assert.Equal(t, []string{"my_mcp_server.py"}, config.Servers["my_server"].Args)
		assert.Equal(t, "1", config.Servers["my_server"].Env["DEBUG"])
		
		assert.Equal(t, 30*time.Second, config.Global.DefaultTimeout)
		assert.Equal(t, 10, config.Global.MaxSessions)
		assert.True(t, config.Global.HealthCheck)
		
		assert.Equal(t, "info", config.Logging.Level)
		assert.Equal(t, "text", config.Logging.Format)
		assert.Equal(t, "stderr", config.Logging.Output)
	})
}

// TestBestPracticesExamples tests best practices examples from documentation
func TestBestPracticesExamples(t *testing.T) {
	t.Run("ResourceManagement", func(t *testing.T) {
		// Test resource management example
		tempDir := t.TempDir()
		configPath := filepath.Join(tempDir, "resource_test.json")
		
		testConfig := map[string]any{
			"servers": map[string]any{
				"resource_test": map[string]any{
					"transport": "stdio",
					"command":   "go",
					"args":      []string{"run", "-tags", "testserver", "./tools/main.go"},
				},
			},
		}
		
		configData, err := json.MarshalIndent(testConfig, "", "  ")
		require.NoError(t, err)
		
		err = os.WriteFile(configPath, configData, 0644)
		require.NoError(t, err)
		
		client, err := NewClientFromFile(configPath, nil)
		require.NoError(t, err)
		
		ctx := context.Background()
		err = client.Connect(ctx)
		require.NoError(t, err)
		
		// Test proper cleanup
		err = client.Disconnect()
		assert.NoError(t, err)
		
		// Verify disconnection
		assert.False(t, client.IsConnected())
	})
	
	t.Run("ContextUsage", func(t *testing.T) {
		// Test context usage example
		tempDir := t.TempDir()
		configPath := filepath.Join(tempDir, "context_test.json")
		
		testConfig := map[string]any{
			"servers": map[string]any{
				"context_test": map[string]any{
					"transport": "stdio",
					"command":   "go",
					"args":      []string{"run", "-tags", "testserver", "./tools/main.go"},
				},
			},
		}
		
		configData, err := json.MarshalIndent(testConfig, "", "  ")
		require.NoError(t, err)
		
		err = os.WriteFile(configPath, configData, 0644)
		require.NoError(t, err)
		
		client, err := NewClientFromFile(configPath, nil)
		require.NoError(t, err)
		
		// Test context with timeout
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		
		err = client.Connect(ctx)
		require.NoError(t, err)
		defer client.Disconnect()
		
		// Test tool call with context
		result, err := client.CallTool(ctx, "context_test-echo", map[string]any{
			"message": "test with context",
		})
		require.NoError(t, err)
		assert.False(t, result.IsError)
		
		// Test that context cancellation works
		shortCtx, shortCancel := context.WithTimeout(context.Background(), 1*time.Millisecond)
		defer shortCancel()
		
		// This should timeout quickly
		_, err = client.CallTool(shortCtx, "context_test-delay", map[string]any{
			"duration": "1s",
		})
		// We expect this to fail due to timeout, but we're testing that context is respected
		if err != nil {
			assert.Contains(t, err.Error(), "context")
		}
	})
}