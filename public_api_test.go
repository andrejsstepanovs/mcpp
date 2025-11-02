package mcpp

import (
	"context"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewClient(t *testing.T) {
	config := &Config{
		Servers: map[string]ServerConfig{
			"test-server": {
				Transport: "stdio",
				Command:   "test-command",
			},
		},
	}
	logger := NewDefaultLogger()
	
	client := NewClient(config, logger)
	
	assert.NotNil(t, client)
	assert.Equal(t, config, client.config)
	assert.Equal(t, logger, client.logger)
	assert.False(t, client.connected)
}

func TestNewClientFromFile(t *testing.T) {
	// Test with valid config file
	client, err := NewClientFromFile("testdata/valid_config.json", nil)
	
	assert.NoError(t, err)
	assert.NotNil(t, client)
	assert.NotNil(t, client.logger)
	
	// Test with invalid config file
	_, err = NewClientFromFile("testdata/not_valid.json", nil)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "CONFIG_LOAD_FAILED")
}

func TestNewManager(t *testing.T) {
	config := &Config{
		Servers: map[string]ServerConfig{
			"test-server": {
				Transport: "stdio",
				Command:   "test-command",
			},
		},
	}
	logger := NewDefaultLogger()
	
	manager := NewManager(config, logger)
	
	assert.NotNil(t, manager)
	assert.Equal(t, config, manager.config)
	assert.Equal(t, logger, manager.logger)
	assert.False(t, manager.running)
}

func TestNewManagerFromFile(t *testing.T) {
	// Test with valid config file
	manager, err := NewManagerFromFile("testdata/valid_config.json", nil)
	
	assert.NoError(t, err)
	assert.NotNil(t, manager)
	assert.NotNil(t, manager.logger)
	
	// Test with invalid config file
	_, err = NewManagerFromFile("testdata/not_valid.json", nil)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "CONFIG_LOAD_FAILED")
}

func TestClientConnectNoServers(t *testing.T) {
	config := &Config{Servers: map[string]ServerConfig{}}
	logger := NewDefaultLogger()
	
	client := NewClient(config, logger)
	
	ctx := context.Background()
	err := client.Connect(ctx)
	
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "NO_SERVERS_CONFIGURED")
	assert.False(t, client.connected)
}

func TestClientDisconnect(t *testing.T) {
	config := &Config{
		Servers: map[string]ServerConfig{
			"test-server": {Transport: "stdio", Command: "test-command"},
		},
	}
	logger := NewDefaultLogger()
	
	client := NewClient(config, logger)
	client.connected = true // Simulate connected state
	
	err := client.Disconnect()
	
	assert.NoError(t, err)
	assert.False(t, client.connected)
}

func TestClientIsConnected(t *testing.T) {
	config := &Config{}
	logger := NewDefaultLogger()
	
	client := NewClient(config, logger)
	
	// Test when not connected
	assert.False(t, client.IsConnected())
	
	// Test when marked as connected but no actual sessions
	client.connected = true
	assert.False(t, client.IsConnected()) // Should still be false due to no active sessions
}

func TestManagerAddServer(t *testing.T) {
	// Use a valid configuration from testdata
	manager, err := NewManagerFromFile("testdata/valid_config.json", nil)
	require.NoError(t, err)
	
	serverConfig := ServerConfig{
		Transport: "stdio",
		Command:   "testcommand",
	}
	
	err = manager.AddServer("newserver", serverConfig)
	
	assert.NoError(t, err)
	assert.Contains(t, manager.config.Servers, "newserver")
	assert.Equal(t, serverConfig, manager.config.Servers["newserver"])
}

func TestManagerAddServerAlreadyExists(t *testing.T) {
	config := &Config{
		Servers: map[string]ServerConfig{
			"existingserver": {Transport: "stdio", Command: "test"},
		},
	}
	logger := NewDefaultLogger()
	
	manager := NewManager(config, logger)
	
	serverConfig := ServerConfig{Transport: "stdio", Command: "new-command"}
	err := manager.AddServer("existingserver", serverConfig)
	
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "SERVER_ALREADY_EXISTS")
}

func TestManagerRemoveServer(t *testing.T) {
	config := &Config{
		Servers: map[string]ServerConfig{
			"testserver": {Transport: "stdio", Command: "testcommand"},
		},
	}
	logger := NewDefaultLogger()
	
	manager := NewManager(config, logger)
	
	err := manager.RemoveServer("testserver")
	
	assert.NoError(t, err)
	assert.NotContains(t, manager.config.Servers, "testserver")
}

func TestManagerListServers(t *testing.T) {
	config := &Config{
		Servers: map[string]ServerConfig{
			"server1": {Transport: "stdio", Command: "cmd1"},
			"server2": {Transport: "stdio", Command: "cmd2"},
		},
	}
	logger := NewDefaultLogger()
	
	manager := NewManager(config, logger)
	
	servers := manager.ListServers()
	
	assert.Len(t, servers, 2)
	assert.Contains(t, servers, "server1")
	assert.Contains(t, servers, "server2")
}

func TestManagerStartNoServers(t *testing.T) {
	config := &Config{Servers: make(map[string]ServerConfig)}
	logger := NewDefaultLogger()
	
	manager := NewManager(config, logger)
	
	ctx := context.Background()
	err := manager.Start(ctx)
	
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "NO_SERVERS_CONFIGURED")
	assert.False(t, manager.running)
}

func TestManagerStop(t *testing.T) {
	config := &Config{
		Servers: map[string]ServerConfig{
			"testserver": {Transport: "stdio", Command: "testcommand"},
		},
	}
	logger := NewDefaultLogger()
	
	manager := NewManager(config, logger)
	manager.running = true // Simulate running state
	
	err := manager.Stop()
	
	assert.NoError(t, err)
	assert.False(t, manager.running)
}

func TestManagerIsRunning(t *testing.T) {
	config := &Config{}
	logger := NewDefaultLogger()
	
	manager := NewManager(config, logger)
	
	assert.False(t, manager.IsRunning())
	
	manager.running = true
	assert.True(t, manager.IsRunning())
}

func TestGetClient(t *testing.T) {
	// Reset global state
	resetGlobalState()
	
	// Create a temporary config file
	tempDir := t.TempDir()
	configPath := filepath.Join(tempDir, ".mcp.json")
	configContent := `{
		"servers": {
			"test-server": {
				"transport": "stdio",
				"command": "echo",
				"args": ["hello"]
			}
		}
	}`
	
	err := os.WriteFile(configPath, []byte(configContent), 0644)
	require.NoError(t, err)
	
	// Change to temp directory so config is found
	oldWd, err := os.Getwd()
	require.NoError(t, err)
	defer os.Chdir(oldWd)
	
	err = os.Chdir(tempDir)
	require.NoError(t, err)
	
	client, err := GetClient()
	
	assert.NoError(t, err)
	assert.NotNil(t, client)
	
	// Test singleton behavior - should return same instance
	client2, err := GetClient()
	assert.NoError(t, err)
	assert.Same(t, client, client2)
}

func TestGetManager(t *testing.T) {
	// Reset global state
	resetGlobalState()
	
	// Create a temporary config file
	tempDir := t.TempDir()
	configPath := filepath.Join(tempDir, ".mcp.json")
	configContent := `{
		"servers": {
			"test-server": {
				"transport": "stdio",
				"command": "echo",
				"args": ["hello"]
			}
		}
	}`
	
	err := os.WriteFile(configPath, []byte(configContent), 0644)
	require.NoError(t, err)
	
	// Change to temp directory so config is found
	oldWd, err := os.Getwd()
	require.NoError(t, err)
	defer os.Chdir(oldWd)
	
	err = os.Chdir(tempDir)
	require.NoError(t, err)
	
	manager, err := GetManager()
	
	assert.NoError(t, err)
	assert.NotNil(t, manager)
	
	// Test singleton behavior - should return same instance
	manager2, err := GetManager()
	assert.NoError(t, err)
	assert.Same(t, manager, manager2)
}

func TestCloseGlobalMCPSystem(t *testing.T) {
	// Reset global state
	resetGlobalState()
	
	// Should not panic even with no initialized instances
	CloseGlobalMCPSystem()
}

func TestShutdownDeprecated(t *testing.T) {
	// Reset global state
	resetGlobalState()
	
	// Should not panic even with no initialized instances
	Shutdown()
}

// Helper function to reset global state for testing
func resetGlobalState() {
	globalClient = nil
	globalManager = nil
	globalOnce = sync.Once{}
	
	legacyMCPSystem = nil
	legacyOnce = sync.Once{}
}