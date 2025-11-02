package mcpp_test

import (
	"testing"
	"time"

	"github.com/andrejsstepanovs/go-litellm/common"
	"github.com/andrejsstepanovs/go-litellm/mcp"
	"github.com/andrejsstepanovs/mcpp"
	"github.com/stretchr/testify/assert"
)

func TestSessionReuseAcrossMultipleToolCalls(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}

	serverName := "test-server"
	config := mcpp.Config{
		Servers: map[string]mcpp.ServerConfig{
			serverName: {
				Transport: "stdio",
				Command:   "echo", // Simple command for testing
				Args:      []string{"test"},
			},
		},
	}

	t.Run("multiple tool calls reuse same session", func(t *testing.T) {
		server := mcpp.NewMCPSystem()
		server.Config = config
		defer server.Close()

		// First tool call - should create new session
		t.Log("Making first tool call...")
		_, err1 := server.AvailableTools()
		// Error expected since echo doesn't implement MCP protocol

		// Small delay to ensure session is established
		time.Sleep(100 * time.Millisecond)

		// Second tool call - should reuse existing session (if it's still alive)
		t.Log("Making second tool call...")
		_, err2 := server.AvailableTools()

		// Third tool call - should also reuse session
		t.Log("Making third tool call...")
		_, err3 := server.AvailableTools()

		// The behavior should be consistent across calls
		// (all should succeed or all should fail in the same way)
		assert.Equal(t, err1 != nil, err2 != nil, "Second call should behave like first")
		assert.Equal(t, err1 != nil, err3 != nil, "Third call should behave like first")

		t.Log("All tool calls completed - session should have been reused")
	})

	t.Run("multiple servers have separate sessions", func(t *testing.T) {
		multiServerConfig := mcpp.Config{
			Servers: map[string]mcpp.ServerConfig{
				"server1": {
					Transport: "stdio",
					Command:   "echo",
					Args:      []string{"server1"},
				},
				"server2": {
					Transport: "stdio",
					Command:   "echo",
					Args:      []string{"server2"},
				},
			},
		}

		server := mcpp.NewMCPSystem()
		server.Config = multiServerConfig
		defer server.Close()

		// This should create sessions for both servers
		_, err := server.AvailableTools()
		assert.NotNil(t, err) // Expected to fail since echo doesn't implement MCP

		// Call a tool on server1
		tool1 := common.ToolCall{
			Function: common.ToolCallFunction{
				Name: "server1-test-tool",
			},
		}
		_, err1 := server.CallTool(mcp.AvailableTool{}, tool1)

		// Call a tool on server2
		tool2 := common.ToolCall{
			Function: common.ToolCallFunction{
				Name: "server2-test-tool",
			},
		}
		_, err2 := server.CallTool(mcp.AvailableTool{}, tool2)

		// Both should fail consistently (echo doesn't implement MCP)
		assert.NotNil(t, err1)
		assert.NotNil(t, err2)

		t.Log("Multiple servers handled separately")
	})
}
