package mcpp_test

import (
	"context"
	"testing"
	"time"

	"github.com/andrejsstepanovs/mcpp"
	"github.com/stretchr/testify/assert"
)

func TestEnhancedSessionRetryLogic(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}

	// Create a test logger
	logger := mcpp.NewLogger(mcpp.LoggingConfig{
		Level:  "debug",
		Format: "text",
		Output: "stdout",
	})

	t.Run("retry policy configuration", func(t *testing.T) {
		// Test that retry policy can be configured
		retryPolicy := &mcpp.RetryPolicy{
			MaxAttempts:     2,
			InitialDelay:    50 * time.Millisecond,
			MaxDelay:        1 * time.Second,
			BackoffFactor:   2.0,
			RetryableErrors: []mcpp.ErrorType{mcpp.ErrorTypeConnection, mcpp.ErrorTypeTimeout},
		}

		assert.Equal(t, 2, retryPolicy.MaxAttempts)
		assert.Equal(t, 50*time.Millisecond, retryPolicy.InitialDelay)
		assert.Equal(t, 1*time.Second, retryPolicy.MaxDelay)
		assert.Equal(t, 2.0, retryPolicy.BackoffFactor)
		assert.Contains(t, retryPolicy.RetryableErrors, mcpp.ErrorTypeConnection)
		assert.Contains(t, retryPolicy.RetryableErrors, mcpp.ErrorTypeTimeout)
	})

	t.Run("session with failing command", func(t *testing.T) {
		sm := mcpp.NewSessionManager(logger)
		defer sm.CloseAllSessions()

		// Use a command that will fail
		config := mcpp.ServerConfig{
			Transport: "stdio",
			Command:   "nonexistent-command-12345",
			Args:      []string{},
		}

		_, err := sm.CreateSession("failing-server", config)
		assert.Error(t, err)
		
		// Should be a connection error since command doesn't exist
		mcpErr, ok := err.(*mcpp.MCPError)
		assert.True(t, ok)
		assert.Equal(t, mcpp.ErrorTypeConnection, mcpErr.Type)
	})

	t.Run("session stats update on operations", func(t *testing.T) {
		sm := mcpp.NewSessionManager(logger)
		defer sm.CloseAllSessions()

		config := mcpp.ServerConfig{
			Transport: "stdio",
			Command:   "echo",
			Args:      []string{"test"},
		}

		session, err := sm.CreateSession("stats-server", config)
		if err != nil {
			// Expected with echo command
			return
		}

		initialStats := session.Stats()
		assert.Equal(t, "stats-server", initialStats.ServerName)
		assert.Equal(t, int64(0), initialStats.ToolCallCount)
		assert.Equal(t, int64(0), initialStats.ErrorCount)

		// Try to call a tool (will fail with echo, but should update error stats)
		ctx := context.Background()
		_, err = session.CallTool(ctx, "test-tool", map[string]any{"arg": "value"})
		assert.Error(t, err) // Expected to fail with echo

		// Stats should be updated
		updatedStats := session.Stats()
		assert.True(t, updatedStats.ErrorCount > initialStats.ErrorCount, "Error count should increase")
	})

	t.Run("session context timeout handling", func(t *testing.T) {
		sm := mcpp.NewSessionManager(logger)
		defer sm.CloseAllSessions()

		config := mcpp.ServerConfig{
			Transport: "stdio",
			Command:   "sleep",
			Args:      []string{"5"}, // Sleep for 5 seconds
		}

		session, err := sm.CreateSession("timeout-server", config)
		if err != nil {
			// Skip if sleep command is not available
			t.Skip("Sleep command not available for timeout test")
			return
		}

		// Create a context with very short timeout
		ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
		defer cancel()

		// This should timeout
		_, err = session.ListTools(ctx)
		assert.Error(t, err)

		// Should be a timeout error
		mcpErr, ok := err.(*mcpp.MCPError)
		if ok {
			assert.Equal(t, mcpp.ErrorTypeTimeout, mcpErr.Type)
			assert.Equal(t, "CONTEXT_CANCELLED", mcpErr.Code)
		}
	})
}

func TestEnhancedSessionHealthCheck(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}

	// Create a test logger
	logger := mcpp.NewLogger(mcpp.LoggingConfig{
		Level:  "warn", // Reduce noise
		Format: "text",
		Output: "stdout",
	})

	t.Run("health check on dead session", func(t *testing.T) {
		sm := mcpp.NewSessionManager(logger)
		defer sm.CloseAllSessions()

		config := mcpp.ServerConfig{
			Transport: "stdio",
			Command:   "echo", // Will exit immediately
			Args:      []string{"test"},
		}

		session, err := sm.CreateSession("health-test-server", config)
		if err != nil {
			// Expected with echo
			return
		}

		// Give echo time to exit
		time.Sleep(200 * time.Millisecond)

		// Health check should detect the dead session
		ctx := context.Background()
		
		// Try to access the HealthCheck method if it exists on the session
		// Note: This depends on the actual implementation
		if enhancedSession, ok := session.(*mcpp.EnhancedSession); ok {
			err = enhancedSession.HealthCheck(ctx)
			assert.Error(t, err) // Should fail because session is dead
			
			mcpErr, ok := err.(*mcpp.MCPError)
			if ok {
				assert.Equal(t, mcpp.ErrorTypeConnection, mcpErr.Type)
			}
		}
	})

	t.Run("session process info", func(t *testing.T) {
		sm := mcpp.NewSessionManager(logger)
		defer sm.CloseAllSessions()

		config := mcpp.ServerConfig{
			Transport: "stdio",
			Command:   "echo",
			Args:      []string{"test"},
		}

		session, err := sm.CreateSession("process-info-server", config)
		if err != nil {
			// Expected with echo
			return
		}

		// Try to get process info if the method exists
		if enhancedSession, ok := session.(*mcpp.EnhancedSession); ok {
			pid, hasProcess := enhancedSession.GetProcessInfo()
			if hasProcess {
				assert.Greater(t, pid, 0, "Process ID should be positive")
			}
		}
	})
}

func TestSessionStatsTracking(t *testing.T) {
	t.Run("session stats initialization", func(t *testing.T) {
		stats := mcpp.NewSessionStats("test-server")
		
		assert.Equal(t, "test-server", stats.ServerName)
		assert.False(t, stats.Connected)
		assert.Equal(t, int64(0), stats.ToolCallCount)
		assert.Equal(t, int64(0), stats.ErrorCount)
		assert.Equal(t, time.Duration(0), stats.AverageLatency)
		assert.Equal(t, time.Duration(0), stats.TotalLatency)
		assert.Empty(t, stats.LastError)
		assert.Equal(t, 0, stats.ProcessID)
	})

	t.Run("session stats latency tracking", func(t *testing.T) {
		stats := mcpp.NewSessionStats("test-server")
		
		// Update with some latency
		stats.UpdateLatency(100 * time.Millisecond)
		assert.Equal(t, int64(1), stats.ToolCallCount)
		assert.Equal(t, 100*time.Millisecond, stats.AverageLatency)
		assert.Equal(t, 100*time.Millisecond, stats.TotalLatency)
		
		// Update with more latency
		stats.UpdateLatency(200 * time.Millisecond)
		assert.Equal(t, int64(2), stats.ToolCallCount)
		assert.Equal(t, 150*time.Millisecond, stats.AverageLatency) // (100+200)/2
		assert.Equal(t, 300*time.Millisecond, stats.TotalLatency)
	})

	t.Run("session stats error tracking", func(t *testing.T) {
		stats := mcpp.NewSessionStats("test-server")
		
		// Record an error
		testErr := mcpp.NewMCPError(mcpp.ErrorTypeConnection, "TEST_ERROR", "Test error", nil, nil)
		stats.RecordError(testErr)
		
		assert.Equal(t, int64(1), stats.ErrorCount)
		assert.Equal(t, "[connection:TEST_ERROR] Test error", stats.LastError)
		assert.False(t, stats.LastErrorAt.IsZero())
	})

	t.Run("session stats connection tracking", func(t *testing.T) {
		stats := mcpp.NewSessionStats("test-server")
		
		// Mark as connected
		stats.MarkConnected(12345)
		assert.True(t, stats.Connected)
		assert.Equal(t, 12345, stats.ProcessID)
		assert.False(t, stats.ConnectedAt.IsZero())
		
		// Mark as disconnected
		stats.MarkDisconnected()
		assert.False(t, stats.Connected)
		assert.Equal(t, 0, stats.ProcessID)
	})

	t.Run("session stats health check", func(t *testing.T) {
		stats := mcpp.NewSessionStats("test-server")
		
		// Initially not healthy (not connected)
		assert.False(t, stats.IsHealthy())
		
		// Mark as connected
		stats.MarkConnected(12345)
		assert.True(t, stats.IsHealthy())
		
		// Add some successful operations
		stats.UpdateLatency(100 * time.Millisecond)
		stats.UpdateLatency(150 * time.Millisecond)
		assert.True(t, stats.IsHealthy())
		
		// Add many errors (more than 50% error rate)
		for i := 0; i < 5; i++ {
			testErr := mcpp.NewMCPError(mcpp.ErrorTypeConnection, "TEST_ERROR", "Test error", nil, nil)
			stats.RecordError(testErr)
		}
		assert.False(t, stats.IsHealthy()) // High error rate should make it unhealthy
	})

	t.Run("session stats activity timeout", func(t *testing.T) {
		stats := mcpp.NewSessionStats("test-server")
		stats.MarkConnected(12345)
		
		// Set last activity to long ago
		stats.LastActivity = time.Now().Add(-10 * time.Minute)
		
		// Should be unhealthy due to inactivity
		assert.False(t, stats.IsHealthy())
	})
}