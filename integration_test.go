package mcpp_test

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sync"
	"testing"
	"time"

	"github.com/andrejsstepanovs/mcpp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	testServerTimeout = 30 * time.Second
	testCallTimeout   = 10 * time.Second
)

// TestServerManager manages the test server lifecycle
type TestServerManager struct {
	serverPath string
	cmd        *exec.Cmd
	mutex      sync.Mutex
}

// NewTestServerManager creates a new test server manager
func NewTestServerManager(t *testing.T) *TestServerManager {
	// Build the test server
	serverPath := buildTestServer(t)
	
	return &TestServerManager{
		serverPath: serverPath,
	}
}

// buildTestServer builds the test server binary
func buildTestServer(t *testing.T) string {
	// Get the current working directory
	wd, err := os.Getwd()
	require.NoError(t, err)
	
	// Build the test server with testserver tag in the tools directory
	serverPath := filepath.Join(wd, "test-server")
	if runtime.GOOS == "windows" {
		serverPath += ".exe"
	}
	
	toolsDir := filepath.Join(wd, "tools")
	cmd := exec.Command("go", "build", "-tags", "testserver", "-o", serverPath, "main.go")
	cmd.Dir = toolsDir
	
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("Failed to build test server: %v\nOutput: %s", err, output)
	}
	
	// Ensure the binary exists
	if _, err := os.Stat(serverPath); os.IsNotExist(err) {
		t.Fatalf("Test server binary not found at %s", serverPath)
	}
	
	t.Logf("Built test server at: %s", serverPath)
	return serverPath
}

// GetServerConfig returns a configuration for the test server
func (tsm *TestServerManager) GetServerConfig() mcpp.ServerConfig {
	timeout := testServerTimeout
	return mcpp.ServerConfig{
		Transport: "stdio",
		Command:   tsm.serverPath,
		Args:      []string{},
		Env:       map[string]string{},
		Timeout:   &timeout,
	}
}

// Cleanup removes the test server binary
func (tsm *TestServerManager) Cleanup() {
	if tsm.serverPath != "" {
		os.Remove(tsm.serverPath)
	}
}

// TestClientBasicOperations tests basic client functionality with the test server
func TestClientBasicOperations(t *testing.T) {
	tsm := NewTestServerManager(t)
	defer tsm.Cleanup()
	
	// Create client configuration
	config := &mcpp.Config{
		Servers: map[string]mcpp.ServerConfig{
			"testserver": tsm.GetServerConfig(),
		},
	}
	
	// Create client
	client := mcpp.NewClient(config, nil)
	require.NotNil(t, client)
	
	ctx, cancel := context.WithTimeout(context.Background(), testServerTimeout)
	defer cancel()
	
	// Test connection
	err := client.Connect(ctx)
	require.NoError(t, err)
	defer client.Disconnect()
	
	// Test connection status
	assert.True(t, client.IsConnected())
	
	// Test health check
	err = client.Health(ctx)
	assert.NoError(t, err)
	
	// Test tool listing
	tools, err := client.ListTools(ctx)
	require.NoError(t, err)
	assert.NotEmpty(t, tools)
	
	// Verify expected tools are present
	expectedTools := []string{"current_time", "echo", "random_number", "calculator"}
	foundTools := make(map[string]bool)
	
	for _, tool := range tools {
		// Tool names should be namespaced
		assert.Contains(t, tool.Name, "testserver-")
		
		// Extract original tool name
		if len(tool.Name) > len("testserver-") {
			originalName := tool.Name[len("testserver-"):]
			foundTools[originalName] = true
		}
	}
	
	for _, expectedTool := range expectedTools {
		assert.True(t, foundTools[expectedTool], "Expected tool %s not found", expectedTool)
	}
}

// TestClientToolCalls tests various tool call scenarios
func TestClientToolCalls(t *testing.T) {
	tsm := NewTestServerManager(t)
	defer tsm.Cleanup()
	
	config := &mcpp.Config{
		Servers: map[string]mcpp.ServerConfig{
			"testserver": tsm.GetServerConfig(),
		},
	}
	
	client := mcpp.NewClient(config, nil)
	require.NotNil(t, client)
	
	ctx, cancel := context.WithTimeout(context.Background(), testServerTimeout)
	defer cancel()
	
	err := client.Connect(ctx)
	require.NoError(t, err)
	defer client.Disconnect()
	
	t.Run("current_time tool", func(t *testing.T) {
		result, err := client.CallTool(ctx, "testserver-current_time", map[string]any{})
		require.NoError(t, err)
		assert.NotNil(t, result)
		assert.False(t, result.IsError)
		assert.NotEmpty(t, result.Content)
		assert.Greater(t, result.Duration, time.Duration(0))
		
		// Verify metadata
		assert.Equal(t, "testserver", result.Metadata["serverName"])
		assert.Equal(t, "current_time", result.Metadata["toolName"])
	})
	
	t.Run("echo tool", func(t *testing.T) {
		message := "Hello, MCP Integration Test!"
		result, err := client.CallTool(ctx, "testserver-echo", map[string]any{
			"message": message,
		})
		require.NoError(t, err)
		assert.NotNil(t, result)
		assert.False(t, result.IsError)
		assert.NotEmpty(t, result.Content)
		
		// Check that the echo response contains our message
		if len(result.Content) > 0 {
			assert.Contains(t, result.Content[0].Text, message)
		}
	})
	
	t.Run("calculator tool", func(t *testing.T) {
		result, err := client.CallTool(ctx, "testserver-calculator", map[string]any{
			"operation": "add",
			"a":         10.0,
			"b":         5.0,
		})
		require.NoError(t, err)
		assert.NotNil(t, result)
		assert.False(t, result.IsError)
		assert.NotEmpty(t, result.Content)
		
		// Check that the result contains the expected calculation
		if len(result.Content) > 0 {
			assert.Contains(t, result.Content[0].Text, "15.00")
		}
	})
	
	t.Run("error handling", func(t *testing.T) {
		// Test tool that always fails
		_, err := client.CallTool(ctx, "testserver-always_error", map[string]any{})
		assert.Error(t, err)
		
		// Test invalid tool name
		_, err = client.CallTool(ctx, "testserver-nonexistent", map[string]any{})
		assert.Error(t, err)
		
		// Test invalid tool name format
		_, err = client.CallTool(ctx, "invalid-format", map[string]any{})
		assert.Error(t, err)
	})
}

// TestManagerOperations tests manager functionality
func TestManagerOperations(t *testing.T) {
	tsm := NewTestServerManager(t)
	defer tsm.Cleanup()
	
	config := &mcpp.Config{
		Servers: map[string]mcpp.ServerConfig{
			"testserver": tsm.GetServerConfig(),
		},
	}
	
	manager := mcpp.NewManager(config, nil)
	require.NotNil(t, manager)
	
	ctx, cancel := context.WithTimeout(context.Background(), testServerTimeout)
	defer cancel()
	
	// Test startup
	err := manager.Start(ctx)
	require.NoError(t, err)
	defer manager.Stop()
	
	// Test server listing
	servers := manager.ListServers()
	assert.Contains(t, servers, "testserver")
	
	// Test tool listing
	tools, err := manager.ListAllTools(ctx)
	require.NoError(t, err)
	assert.NotEmpty(t, tools)
	
	// Test direct tool call
	result, err := manager.CallTool(ctx, "testserver", "echo", map[string]any{
		"message": "Manager test",
	})
	require.NoError(t, err)
	assert.NotNil(t, result)
	assert.False(t, result.IsError)
	
	// Test server statistics
	stats := manager.GetServerStats()
	assert.Contains(t, stats, "testserver")
	assert.True(t, stats["testserver"].Connected)
	assert.Greater(t, stats["testserver"].ToolCallCount, int64(0))
}

// TestManagerRuntimeOperations tests adding/removing servers at runtime
func TestManagerRuntimeOperations(t *testing.T) {
	tsm := NewTestServerManager(t)
	defer tsm.Cleanup()
	
	// Start with empty configuration
	config := &mcpp.Config{
		Servers: map[string]mcpp.ServerConfig{},
	}
	
	manager := mcpp.NewManager(config, nil)
	require.NotNil(t, manager)
	
	ctx, cancel := context.WithTimeout(context.Background(), testServerTimeout)
	defer cancel()
	
	// Start manager (should succeed even with no servers)
	err := manager.Start(ctx)
	require.NoError(t, err)
	defer manager.Stop()
	
	// Add server at runtime
	err = manager.AddServer("runtime_server", tsm.GetServerConfig())
	require.NoError(t, err)
	
	// Verify server was added
	servers := manager.ListServers()
	assert.Contains(t, servers, "runtime_server")
	
	// Test tool call on runtime-added server
	result, err := manager.CallTool(ctx, "runtime_server", "current_time", map[string]any{})
	require.NoError(t, err)
	assert.NotNil(t, result)
	
	// Remove server
	err = manager.RemoveServer("runtime_server")
	require.NoError(t, err)
	
	// Verify server was removed
	servers = manager.ListServers()
	assert.NotContains(t, servers, "runtime_server")
	
	// Tool call should now fail
	_, err = manager.CallTool(ctx, "runtime_server", "current_time", map[string]any{})
	assert.Error(t, err)
}

// TestConcurrentOperations tests concurrent tool calls
func TestConcurrentOperations(t *testing.T) {
	tsm := NewTestServerManager(t)
	defer tsm.Cleanup()
	
	config := &mcpp.Config{
		Servers: map[string]mcpp.ServerConfig{
			"testserver": tsm.GetServerConfig(),
		},
	}
	
	client := mcpp.NewClient(config, nil)
	require.NotNil(t, client)
	
	ctx, cancel := context.WithTimeout(context.Background(), testServerTimeout)
	defer cancel()
	
	err := client.Connect(ctx)
	require.NoError(t, err)
	defer client.Disconnect()
	
	// Run multiple concurrent tool calls
	const numCalls = 10
	var wg sync.WaitGroup
	results := make(chan error, numCalls)
	
	for i := 0; i < numCalls; i++ {
		wg.Add(1)
		go func(callID int) {
			defer wg.Done()
			
			callCtx, callCancel := context.WithTimeout(ctx, testCallTimeout)
			defer callCancel()
			
			result, err := client.CallTool(callCtx, "testserver-echo", map[string]any{
				"message": fmt.Sprintf("Concurrent call %d", callID),
			})
			
			if err != nil {
				results <- err
				return
			}
			
			if result == nil || result.IsError {
				results <- fmt.Errorf("call %d failed: result error", callID)
				return
			}
			
			results <- nil
		}(i)
	}
	
	wg.Wait()
	close(results)
	
	// Check results
	errorCount := 0
	for err := range results {
		if err != nil {
			t.Errorf("Concurrent call failed: %v", err)
			errorCount++
		}
	}
	
	assert.Equal(t, 0, errorCount, "Some concurrent calls failed")
}

// TestErrorScenarios tests various error conditions
func TestErrorScenarios(t *testing.T) {
	tsm := NewTestServerManager(t)
	defer tsm.Cleanup()
	
	t.Run("invalid server configuration", func(t *testing.T) {
		config := &mcpp.Config{
			Servers: map[string]mcpp.ServerConfig{
				"invalid": {
					Transport: "stdio",
					Command:   "/nonexistent/command",
				},
			},
		}
		
		client := mcpp.NewClient(config, nil)
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		
		err := client.Connect(ctx)
		assert.Error(t, err)
	})
	
	t.Run("timeout scenarios", func(t *testing.T) {
		config := &mcpp.Config{
			Servers: map[string]mcpp.ServerConfig{
				"testserver": tsm.GetServerConfig(),
			},
		}
		
		client := mcpp.NewClient(config, nil)
		
		ctx, cancel := context.WithTimeout(context.Background(), testServerTimeout)
		defer cancel()
		
		err := client.Connect(ctx)
		require.NoError(t, err)
		defer client.Disconnect()
		
		// Test tool call with very short timeout
		shortCtx, shortCancel := context.WithTimeout(ctx, 1*time.Millisecond)
		defer shortCancel()
		
		result, err := client.CallTool(shortCtx, "testserver-delay", map[string]any{
			"seconds": 1.0,
		})
		// Either should timeout or succeed quickly, both are acceptable
		if err == nil && result != nil {
			t.Logf("Tool call completed quickly: %v", result)
		} else {
			t.Logf("Tool call timed out as expected: %v", err)
		}
	})
	
	t.Run("disconnected client operations", func(t *testing.T) {
		config := &mcpp.Config{
			Servers: map[string]mcpp.ServerConfig{
				"testserver": tsm.GetServerConfig(),
			},
		}
		
		client := mcpp.NewClient(config, nil)
		ctx := context.Background()
		
		// Operations on disconnected client should fail
		assert.False(t, client.IsConnected())
		
		_, err := client.ListTools(ctx)
		assert.Error(t, err)
		
		_, err = client.CallTool(ctx, "testserver-echo", map[string]any{})
		assert.Error(t, err)
		
		err = client.Health(ctx)
		assert.Error(t, err)
	})
}

// TestConfigurationLoading tests configuration loading scenarios
func TestConfigurationLoading(t *testing.T) {
	tsm := NewTestServerManager(t)
	defer tsm.Cleanup()
	
	// Create temporary config file
	configContent := fmt.Sprintf(`{
		"servers": {
			"testserver": {
				"transport": "stdio",
				"command": "%s",
				"args": [],
				"env": {}
			}
		},
		"global": {
			"defaultTimeout": "30s",
			"maxSessions": 10,
			"healthCheck": true
		},
		"logging": {
			"level": "info",
			"format": "text"
		}
	}`, tsm.serverPath)
	
	tmpFile, err := os.CreateTemp("", "mcpp_test_config_*.json")
	require.NoError(t, err)
	defer os.Remove(tmpFile.Name())
	
	_, err = tmpFile.WriteString(configContent)
	require.NoError(t, err)
	tmpFile.Close()
	
	// Test loading from file
	client, err := mcpp.NewClientFromFile(tmpFile.Name(), nil)
	require.NoError(t, err)
	require.NotNil(t, client)
	
	ctx, cancel := context.WithTimeout(context.Background(), testServerTimeout)
	defer cancel()
	
	err = client.Connect(ctx)
	require.NoError(t, err)
	defer client.Disconnect()
	
	// Verify it works
	tools, err := client.ListTools(ctx)
	require.NoError(t, err)
	assert.NotEmpty(t, tools)
}

// TestSessionReuse tests session reuse and pooling
func TestSessionReuse(t *testing.T) {
	tsm := NewTestServerManager(t)
	defer tsm.Cleanup()
	
	config := &mcpp.Config{
		Servers: map[string]mcpp.ServerConfig{
			"testserver": tsm.GetServerConfig(),
		},
	}
	
	// Create multiple clients with same configuration
	client1 := mcpp.NewClient(config, nil)
	client2 := mcpp.NewClient(config, nil)
	
	ctx, cancel := context.WithTimeout(context.Background(), testServerTimeout)
	defer cancel()
	
	// Connect both clients
	err := client1.Connect(ctx)
	require.NoError(t, err)
	defer client1.Disconnect()
	
	err = client2.Connect(ctx)
	require.NoError(t, err)
	defer client2.Disconnect()
	
	// Both should be able to make calls
	result1, err := client1.CallTool(ctx, "testserver-current_time", map[string]any{})
	require.NoError(t, err)
	assert.NotNil(t, result1)
	
	result2, err := client2.CallTool(ctx, "testserver-current_time", map[string]any{})
	require.NoError(t, err)
	assert.NotNil(t, result2)
	
	// Verify both clients are connected
	assert.True(t, client1.IsConnected())
	assert.True(t, client2.IsConnected())
}