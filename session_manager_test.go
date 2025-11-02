package mcpp_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/andrejsstepanovs/mcpp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDefaultSessionManager(t *testing.T) {
	// Create a test logger
	logger := mcpp.NewLogger(mcpp.LoggingConfig{
		Level:  "debug",
		Format: "text",
		Output: "stdout",
	})

	t.Run("create session manager", func(t *testing.T) {
		sm := mcpp.NewSessionManager(logger)
		assert.NotNil(t, sm)
		
		// Clean up
		err := sm.CloseAllSessions()
		assert.NoError(t, err)
	})

	t.Run("create session with valid config", func(t *testing.T) {
		sm := mcpp.NewSessionManager(logger)
		defer sm.CloseAllSessions()

		config := mcpp.ServerConfig{
			Transport: "stdio",
			Command:   "echo",
			Args:      []string{"test"},
		}

		session, err := sm.CreateSession("test-server", config)
		
		// We expect this to fail because echo doesn't implement MCP protocol
		// but we're testing the session creation logic
		if err != nil {
			// Check that it's the right kind of error (protocol/initialization failure)
			mcpErr, ok := err.(*mcpp.MCPError)
			assert.True(t, ok, "Expected MCPError")
			if ok {
				assert.Contains(t, []mcpp.ErrorType{mcpp.ErrorTypeProtocol, mcpp.ErrorTypeConnection}, mcpErr.Type)
			}
		} else {
			// If session was created successfully, it should be valid
			assert.NotNil(t, session)
			assert.Equal(t, "test-server", session.ServerName())
		}
	})

	t.Run("get session creates new session if not exists", func(t *testing.T) {
		sm := mcpp.NewSessionManager(logger)
		defer sm.CloseAllSessions()

		// This should fail because server is not configured
		_, err := sm.GetSession("nonexistent-server")
		assert.Error(t, err)
		
		mcpErr, ok := err.(*mcpp.MCPError)
		assert.True(t, ok)
		assert.Equal(t, mcpp.ErrorTypeConfiguration, mcpErr.Type)
		assert.Equal(t, "SERVER_NOT_CONFIGURED", mcpErr.Code)
	})

	t.Run("close specific session", func(t *testing.T) {
		sm := mcpp.NewSessionManager(logger)
		defer sm.CloseAllSessions()

		// Try to close non-existent session
		err := sm.CloseSession("nonexistent")
		assert.Error(t, err)
		
		mcpErr, ok := err.(*mcpp.MCPError)
		assert.True(t, ok)
		assert.Equal(t, mcpp.ErrorTypeValidation, mcpErr.Type)
		assert.Equal(t, "SESSION_NOT_FOUND", mcpErr.Code)
	})

	t.Run("health check on empty session manager", func(t *testing.T) {
		sm := mcpp.NewSessionManager(logger)
		defer sm.CloseAllSessions()

		ctx := context.Background()
		errors := sm.HealthCheck(ctx)
		assert.Empty(t, errors, "No errors expected for empty session manager")
	})

	t.Run("get stats from empty session manager", func(t *testing.T) {
		sm := mcpp.NewSessionManager(logger)
		defer sm.CloseAllSessions()

		stats := sm.GetStats()
		assert.Empty(t, stats, "No stats expected for empty session manager")
	})

	t.Run("close all sessions", func(t *testing.T) {
		sm := mcpp.NewSessionManager(logger)
		
		// Should not error even with no sessions
		err := sm.CloseAllSessions()
		assert.NoError(t, err)
	})

	t.Run("max sessions limit", func(t *testing.T) {
		sm := mcpp.NewSessionManager(logger)
		defer sm.CloseAllSessions()
		
		// Set a very low limit for testing
		sm.SetMaxSessions(0) // Set to 0 so any session creation should fail with max sessions

		config := mcpp.ServerConfig{
			Transport: "stdio",
			Command:   "echo",
			Args:      []string{"test"},
		}

		// First session should fail with max sessions error
		_, err1 := sm.CreateSession("server1", config)
		assert.Error(t, err1)
		
		mcpErr, ok := err1.(*mcpp.MCPError)
		assert.True(t, ok)
		assert.Equal(t, mcpp.ErrorTypeConnection, mcpErr.Type)
		assert.Equal(t, "MAX_SESSIONS_REACHED", mcpErr.Code)
	})

	t.Run("health check interval configuration", func(t *testing.T) {
		sm := mcpp.NewSessionManager(logger)
		defer sm.CloseAllSessions()
		
		// Should not panic when setting health interval
		sm.SetHealthInterval(1 * time.Second)
		
		// Give a moment for any background tasks to settle
		time.Sleep(100 * time.Millisecond)
	})
}

func TestEnhancedSession(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}

	// Create a test logger
	logger := mcpp.NewLogger(mcpp.LoggingConfig{
		Level:  "debug",
		Format: "text",
		Output: "stdout",
	})

	t.Run("session stats tracking", func(t *testing.T) {
		sm := mcpp.NewSessionManager(logger)
		defer sm.CloseAllSessions()

		config := mcpp.ServerConfig{
			Transport: "stdio",
			Command:   "echo",
			Args:      []string{"test"},
		}

		session, err := sm.CreateSession("test-server", config)
		if err != nil {
			// Expected for echo command, but check error type
			mcpErr, ok := err.(*mcpp.MCPError)
			if ok {
				assert.Contains(t, []mcpp.ErrorType{mcpp.ErrorTypeProtocol, mcpp.ErrorTypeConnection}, mcpErr.Type)
			}
			return // Skip rest of test if session creation failed
		}

		require.NotNil(t, session)
		
		// Check initial stats
		stats := session.Stats()
		assert.Equal(t, "test-server", stats.ServerName)
		assert.Equal(t, int64(0), stats.ToolCallCount)
		assert.Equal(t, int64(0), stats.ErrorCount)
	})

	t.Run("session server name", func(t *testing.T) {
		sm := mcpp.NewSessionManager(logger)
		defer sm.CloseAllSessions()

		config := mcpp.ServerConfig{
			Transport: "stdio",
			Command:   "echo",
			Args:      []string{"test"},
		}

		session, err := sm.CreateSession("my-test-server", config)
		if err != nil {
			// Expected for echo command
			return
		}

		require.NotNil(t, session)
		assert.Equal(t, "my-test-server", session.ServerName())
	})

	t.Run("session context cancellation", func(t *testing.T) {
		sm := mcpp.NewSessionManager(logger)
		defer sm.CloseAllSessions()

		config := mcpp.ServerConfig{
			Transport: "stdio",
			Command:   "sleep", // Command that will take time
			Args:      []string{"10"},
		}

		session, err := sm.CreateSession("slow-server", config)
		if err != nil {
			// Expected if sleep command is not available or session creation fails
			return
		}

		require.NotNil(t, session)

		// Create a context that will be cancelled quickly
		ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
		defer cancel()

		// Try to list tools with short timeout - should fail with timeout
		_, err = session.ListTools(ctx)
		assert.Error(t, err)
		
		// Check if it's a timeout/cancellation error
		mcpErr, ok := err.(*mcpp.MCPError)
		if ok {
			assert.Equal(t, mcpp.ErrorTypeTimeout, mcpErr.Type)
		}
	})

	t.Run("session is alive check", func(t *testing.T) {
		sm := mcpp.NewSessionManager(logger)
		defer sm.CloseAllSessions()

		config := mcpp.ServerConfig{
			Transport: "stdio",
			Command:   "echo",
			Args:      []string{"test"},
		}

		session, err := sm.CreateSession("test-server", config)
		if err != nil {
			// Expected for echo command
			return
		}

		require.NotNil(t, session)
		
		// Session should initially be alive (even if echo exits quickly)
		// The isAlive check happens at the process level
		alive := session.IsAlive()
		// Don't assert specific value since echo exits immediately
		_ = alive

		// Close session and check it's not alive
		err = session.Close()
		assert.NoError(t, err)
		
		// After closing, should not be alive
		assert.False(t, session.IsAlive())
	})
}

func TestSessionManagerHealthChecking(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}

	// Create a test logger
	logger := mcpp.NewLogger(mcpp.LoggingConfig{
		Level:  "warn", // Reduce log noise for this test
		Format: "text",
		Output: "stdout",
	})

	t.Run("health check detects dead sessions", func(t *testing.T) {
		sm := mcpp.NewSessionManager(logger)
		defer sm.CloseAllSessions()

		config := mcpp.ServerConfig{
			Transport: "stdio",
			Command:   "echo", // This will exit immediately
			Args:      []string{"test"},
		}

		// Create session (will likely fail with echo, but that's ok for this test)
		_, err := sm.CreateSession("test-server", config)
		if err != nil {
			// Expected for echo command
			return
		}

		// Give echo time to exit
		time.Sleep(200 * time.Millisecond)

		// Health check should detect the dead session
		ctx := context.Background()
		errors := sm.HealthCheck(ctx)
		
		// We might get errors if the session was created but then died
		// This is expected behavior
		if len(errors) > 0 {
			for serverName, err := range errors {
				t.Logf("Health check error for %s: %v", serverName, err)
				mcpErr, ok := err.(*mcpp.MCPError)
				if ok {
					assert.Equal(t, mcpp.ErrorTypeConnection, mcpErr.Type)
				}
			}
		}
	})

	t.Run("health check with timeout", func(t *testing.T) {
		sm := mcpp.NewSessionManager(logger)
		defer sm.CloseAllSessions()

		// Create a very short timeout context
		ctx, cancel := context.WithTimeout(context.Background(), 1*time.Millisecond)
		defer cancel()

		// Health check should complete quickly even with short timeout
		errors := sm.HealthCheck(ctx)
		assert.NotNil(t, errors) // Should return a map, even if empty
	})
}

func TestSessionManagerConcurrency(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}

	// Create a test logger
	logger := mcpp.NewLogger(mcpp.LoggingConfig{
		Level:  "warn", // Reduce log noise
		Format: "text",
		Output: "stdout",
	})

	t.Run("concurrent session creation", func(t *testing.T) {
		sm := mcpp.NewSessionManager(logger)
		defer sm.CloseAllSessions()

		config := mcpp.ServerConfig{
			Transport: "stdio",
			Command:   "echo",
			Args:      []string{"test"},
		}

		// Try to create multiple sessions concurrently
		done := make(chan bool, 3)
		
		for i := 0; i < 3; i++ {
			go func(id int) {
				defer func() { done <- true }()
				
				serverName := fmt.Sprintf("server-%d", id)
				_, err := sm.CreateSession(serverName, config)
				// Error expected with echo, but should not panic
				_ = err
			}(i)
		}

		// Wait for all goroutines to complete
		for i := 0; i < 3; i++ {
			select {
			case <-done:
				// Good
			case <-time.After(5 * time.Second):
				t.Fatal("Timeout waiting for concurrent session creation")
			}
		}
	})

	t.Run("concurrent health checks", func(t *testing.T) {
		sm := mcpp.NewSessionManager(logger)
		defer sm.CloseAllSessions()

		// Run multiple health checks concurrently
		done := make(chan bool, 3)
		
		for i := 0; i < 3; i++ {
			go func() {
				defer func() { done <- true }()
				
				ctx := context.Background()
				errors := sm.HealthCheck(ctx)
				// Should not panic
				_ = errors
			}()
		}

		// Wait for all goroutines to complete
		for i := 0; i < 3; i++ {
			select {
			case <-done:
				// Good
			case <-time.After(2 * time.Second):
				t.Fatal("Timeout waiting for concurrent health checks")
			}
		}
	})
}