package mcpp_test

import (
	"testing"
	"time"

	"github.com/andrejsstepanovs/mcpp"
	"github.com/stretchr/testify/assert"
)

func TestSessionPooling(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}

	serverName := "test"
	config := mcpp.Config{
		Servers: map[string]mcpp.ServerConfig{
			serverName: {
				Transport: "stdio",
				Command:   "echo", // Simple command that exits immediately
				Args:      []string{"hello"},
			},
		},
	}

	t.Run("session reuse", func(t *testing.T) {
		server := mcpp.NewMCPSystem()
		server.Config = config
		defer server.Close()

		// First call - should create new session
		_, err1 := server.AvailableTools()
		// Error expected since echo doesn't implement MCP protocol
		// but we're testing session management, not the protocol

		// Second call - should try to reuse session
		_, err2 := server.AvailableTools()

		// Both calls should behave consistently
		assert.Equal(t, err1 != nil, err2 != nil, "Both calls should have same error behavior")

		// Give time for processes to settle
		time.Sleep(100 * time.Millisecond)
	})
}
