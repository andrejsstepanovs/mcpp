package mcpp_test

import (
	"fmt"
	"testing"

	"github.com/andrejsstepanovs/go-litellm/common"
	"github.com/andrejsstepanovs/go-litellm/mcp"
	"github.com/andrejsstepanovs/mcpp"
	"github.com/stretchr/testify/assert"
)

func TestRubikMCP(t *testing.T) {
	serverName := "rubik"
	config := mcpp.Config{
		Servers: map[string]mcpp.ServerConfig{
			serverName: {
				Transport: "stdio",
				Command:   "rubik_mcp",
				Args: []string{
					"--stdio",
				},
				Env: map[string]string{
					"CONFLUENCE_API_KEY": "RANDOM_API_KEY_FOR_TESTING_PURPOSES",
				},
			},
		},
	}

	t.Run("success tool list", func(t *testing.T) {
		if !testing.Short() {
			t.Skip("skipping test in short mode.")
		}

		server := mcpp.NewMCPSystem()
		server.Config = config

		tools, err := server.AvailableTools()
		assert.NoError(t, err)
		assert.NotEmpty(t, tools)

		for _, tool := range tools {
			fmt.Printf("%s (%s)\n", tool.Name, tool.Description)
		}
	})

	t.Run("success tool call", func(t *testing.T) {
		if !testing.Short() {
			t.Skip("skipping test in short mode.")
		}

		server := mcpp.NewMCPSystem()
		server.Config = config

		tools, err := server.AvailableTools()
		assert.NoError(t, err)
		assert.NotEmpty(t, tools)

		tool := common.ToolCall{
			Function: common.ToolCallFunction{
				Name: fmt.Sprintf("%s-%s", serverName, "current_datetime_and_week_number"),
			},
		}

		resp, err := server.CallTool(mcp.AvailableTool{}, tool)
		assert.NoError(t, err)
		assert.NotEmpty(t, resp)
		assert.Len(t, resp, 1)

		for _, r := range resp {
			assert.NotEmpty(t, r.Text)
			assert.Equal(t, "text", r.Type)
			assert.Contains(t, r.Text, "datetime")
			assert.Contains(t, r.Text, "iso_week")
		}
	})
}

func TestChromeMCP(t *testing.T) {
	serverName := "chrome"
	config := mcpp.Config{
		Servers: map[string]mcpp.ServerConfig{
			serverName: {
				Transport: "stdio",
				Command:   "npx",
				Args: []string{
					"-y", "chrome-devtools-mcp@latest", "--browserUrl", "http://127.0.0.1:9222",
				},
			},
		},
	}

	t.Run("success chrome tool list", func(t *testing.T) {
		if !testing.Short() {
			t.Skip("skipping test in short mode.")
		}

		server := mcpp.NewMCPSystem()
		server.Config = config

		tools, err := server.AvailableTools()
		assert.NoError(t, err)
		assert.NotEmpty(t, tools)

		for _, tool := range tools {
			fmt.Printf("## %q (%v+)\n", tool.Name, tool.InputSchema)
		}
	})

	t.Run("success tool call", func(t *testing.T) {
		if !testing.Short() {
			t.Skip("skipping test in short mode.")
		}

		server := mcpp.NewMCPSystem()
		server.Config = config

		tools, err := server.AvailableTools()
		assert.NoError(t, err)
		assert.NotEmpty(t, tools)

		tool := common.ToolCall{
			Function: common.ToolCallFunction{
				Name:      fmt.Sprintf("%s-%s", serverName, "list_pages"),
				Arguments: common.Arguments{},
			},
		}

		resp, err := server.CallTool(mcp.AvailableTool{}, tool)
		assert.NoError(t, err)
		assert.NotEmpty(t, resp)
		assert.Len(t, resp, 1)

		for _, r := range resp {
			assert.NotEmpty(t, r.Text)
			assert.Equal(t, "text", r.Type)
			assert.Contains(t, r.Text, "mail")
		}
	})
}
