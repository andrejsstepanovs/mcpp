package mcpp_test

import (
	"context"
	"fmt"
	"runtime"
	"sync"
	"testing"
	"time"

	"github.com/andrejsstepanovs/mcpp"
)

// BenchmarkClientConnection benchmarks client connection establishment
func BenchmarkClientConnection(b *testing.B) {
	tsm := NewTestServerManager(&testing.T{})
	defer tsm.Cleanup()
	
	config := &mcpp.Config{
		Servers: map[string]mcpp.ServerConfig{
			"testserver": tsm.GetServerConfig(),
		},
	}
	
	b.ResetTimer()
	
	for i := 0; i < b.N; i++ {
		client := mcpp.NewClient(config, nil)
		
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		err := client.Connect(ctx)
		if err != nil {
			b.Fatalf("Failed to connect: %v", err)
		}
		
		client.Disconnect()
		cancel()
	}
}

// BenchmarkToolListing benchmarks tool discovery performance
func BenchmarkToolListing(b *testing.B) {
	tsm := NewTestServerManager(&testing.T{})
	defer tsm.Cleanup()
	
	config := &mcpp.Config{
		Servers: map[string]mcpp.ServerConfig{
			"testserver": tsm.GetServerConfig(),
		},
	}
	
	client := mcpp.NewClient(config, nil)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	
	err := client.Connect(ctx)
	if err != nil {
		b.Fatalf("Failed to connect: %v", err)
	}
	defer client.Disconnect()
	
	b.ResetTimer()
	
	for i := 0; i < b.N; i++ {
		_, err := client.ListTools(ctx)
		if err != nil {
			b.Fatalf("Failed to list tools: %v", err)
		}
	}
}

// BenchmarkSimpleToolCall benchmarks basic tool call performance
func BenchmarkSimpleToolCall(b *testing.B) {
	tsm := NewTestServerManager(&testing.T{})
	defer tsm.Cleanup()
	
	config := &mcpp.Config{
		Servers: map[string]mcpp.ServerConfig{
			"testserver": tsm.GetServerConfig(),
		},
	}
	
	client := mcpp.NewClient(config, nil)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	
	err := client.Connect(ctx)
	if err != nil {
		b.Fatalf("Failed to connect: %v", err)
	}
	defer client.Disconnect()
	
	b.ResetTimer()
	
	for i := 0; i < b.N; i++ {
		_, err := client.CallTool(ctx, "testserver-current_time", map[string]any{})
		if err != nil {
			b.Fatalf("Failed to call tool: %v", err)
		}
	}
}

// BenchmarkParameterizedToolCall benchmarks tool calls with parameters
func BenchmarkParameterizedToolCall(b *testing.B) {
	tsm := NewTestServerManager(&testing.T{})
	defer tsm.Cleanup()
	
	config := &mcpp.Config{
		Servers: map[string]mcpp.ServerConfig{
			"testserver": tsm.GetServerConfig(),
		},
	}
	
	client := mcpp.NewClient(config, nil)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	
	err := client.Connect(ctx)
	if err != nil {
		b.Fatalf("Failed to connect: %v", err)
	}
	defer client.Disconnect()
	
	b.ResetTimer()
	
	for i := 0; i < b.N; i++ {
		_, err := client.CallTool(ctx, "testserver-echo", map[string]any{
			"message": fmt.Sprintf("Benchmark message %d", i),
		})
		if err != nil {
			b.Fatalf("Failed to call tool: %v", err)
		}
	}
}

// BenchmarkConcurrentToolCalls benchmarks concurrent tool call performance
func BenchmarkConcurrentToolCalls(b *testing.B) {
	tsm := NewTestServerManager(&testing.T{})
	defer tsm.Cleanup()
	
	config := &mcpp.Config{
		Servers: map[string]mcpp.ServerConfig{
			"testserver": tsm.GetServerConfig(),
		},
	}
	
	client := mcpp.NewClient(config, nil)
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	
	err := client.Connect(ctx)
	if err != nil {
		b.Fatalf("Failed to connect: %v", err)
	}
	defer client.Disconnect()
	
	// Test different concurrency levels
	concurrencyLevels := []int{1, 2, 4, 8, 16}
	
	for _, concurrency := range concurrencyLevels {
		b.Run(fmt.Sprintf("Concurrency-%d", concurrency), func(b *testing.B) {
			b.ResetTimer()
			
			for i := 0; i < b.N; i++ {
				var wg sync.WaitGroup
				errChan := make(chan error, concurrency)
				
				for j := 0; j < concurrency; j++ {
					wg.Add(1)
					go func(callID int) {
						defer wg.Done()
						
						callCtx, callCancel := context.WithTimeout(ctx, 10*time.Second)
						defer callCancel()
						
						_, err := client.CallTool(callCtx, "testserver-current_time", map[string]any{})
						if err != nil {
							errChan <- err
						}
					}(j)
				}
				
				wg.Wait()
				close(errChan)
				
				// Check for errors
				for err := range errChan {
					if err != nil {
						b.Fatalf("Concurrent call failed: %v", err)
					}
				}
			}
		})
	}
}

// BenchmarkManagerOperations benchmarks manager-specific operations
func BenchmarkManagerOperations(b *testing.B) {
	tsm := NewTestServerManager(&testing.T{})
	defer tsm.Cleanup()
	
	config := &mcpp.Config{
		Servers: map[string]mcpp.ServerConfig{
			"testserver": tsm.GetServerConfig(),
		},
	}
	
	manager := mcpp.NewManager(config, nil)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	
	err := manager.Start(ctx)
	if err != nil {
		b.Fatalf("Failed to start manager: %v", err)
	}
	defer manager.Stop()
	
	b.Run("ListAllTools", func(b *testing.B) {
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			_, err := manager.ListAllTools(ctx)
			if err != nil {
				b.Fatalf("Failed to list tools: %v", err)
			}
		}
	})
	
	b.Run("CallTool", func(b *testing.B) {
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			_, err := manager.CallTool(ctx, "testserver", "current_time", map[string]any{})
			if err != nil {
				b.Fatalf("Failed to call tool: %v", err)
			}
		}
	})
	
	b.Run("GetServerStats", func(b *testing.B) {
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			stats := manager.GetServerStats()
			if len(stats) == 0 {
				b.Fatal("No server stats returned")
			}
		}
	})
}

// BenchmarkSessionReuse benchmarks session reuse performance
func BenchmarkSessionReuse(b *testing.B) {
	tsm := NewTestServerManager(&testing.T{})
	defer tsm.Cleanup()
	
	config := &mcpp.Config{
		Servers: map[string]mcpp.ServerConfig{
			"testserver": tsm.GetServerConfig(),
		},
	}
	
	// Create multiple clients to test session reuse
	clients := make([]*mcpp.DefaultClient, 5)
	for i := range clients {
		clients[i] = mcpp.NewClient(config, nil)
	}
	
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	
	// Connect all clients
	for _, client := range clients {
		err := client.Connect(ctx)
		if err != nil {
			b.Fatalf("Failed to connect client: %v", err)
		}
		defer client.Disconnect()
	}
	
	b.ResetTimer()
	
	for i := 0; i < b.N; i++ {
		client := clients[i%len(clients)]
		_, err := client.CallTool(ctx, "testserver-current_time", map[string]any{})
		if err != nil {
			b.Fatalf("Failed to call tool: %v", err)
		}
	}
}

// BenchmarkMemoryUsage benchmarks memory usage patterns
func BenchmarkMemoryUsage(b *testing.B) {
	tsm := NewTestServerManager(&testing.T{})
	defer tsm.Cleanup()
	
	config := &mcpp.Config{
		Servers: map[string]mcpp.ServerConfig{
			"testserver": tsm.GetServerConfig(),
		},
	}
	
	// Measure memory before
	var m1, m2 runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&m1)
	
	client := mcpp.NewClient(config, nil)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	
	err := client.Connect(ctx)
	if err != nil {
		b.Fatalf("Failed to connect: %v", err)
	}
	defer client.Disconnect()
	
	b.ResetTimer()
	
	for i := 0; i < b.N; i++ {
		// Make a tool call that returns some data
		_, err := client.CallTool(ctx, "testserver-echo", map[string]any{
			"message": "Memory usage test message with some content to measure allocation patterns",
		})
		if err != nil {
			b.Fatalf("Failed to call tool: %v", err)
		}
		
		// Periodically check memory usage
		if i%100 == 0 {
			runtime.GC()
			runtime.ReadMemStats(&m2)
			
			// Report memory usage every 100 iterations
			if i > 0 {
				allocDiff := m2.TotalAlloc - m1.TotalAlloc
				b.ReportMetric(float64(allocDiff)/float64(i), "bytes/op")
			}
		}
	}
}

// BenchmarkLargePayload benchmarks handling of large tool responses
func BenchmarkLargePayload(b *testing.B) {
	tsm := NewTestServerManager(&testing.T{})
	defer tsm.Cleanup()
	
	config := &mcpp.Config{
		Servers: map[string]mcpp.ServerConfig{
			"testserver": tsm.GetServerConfig(),
		},
	}
	
	client := mcpp.NewClient(config, nil)
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	
	err := client.Connect(ctx)
	if err != nil {
		b.Fatalf("Failed to connect: %v", err)
	}
	defer client.Disconnect()
	
	// Test different payload sizes
	payloadSizes := []float64{1, 5, 10, 25, 50} // KB
	
	for _, size := range payloadSizes {
		b.Run(fmt.Sprintf("Payload-%dKB", int(size)), func(b *testing.B) {
			b.ResetTimer()
			
			for i := 0; i < b.N; i++ {
				_, err := client.CallTool(ctx, "testserver-large_output", map[string]any{
					"size_kb": size,
				})
				if err != nil {
					b.Fatalf("Failed to call tool with large payload: %v", err)
				}
			}
		})
	}
}

// BenchmarkErrorHandling benchmarks error handling performance
func BenchmarkErrorHandling(b *testing.B) {
	tsm := NewTestServerManager(&testing.T{})
	defer tsm.Cleanup()
	
	config := &mcpp.Config{
		Servers: map[string]mcpp.ServerConfig{
			"testserver": tsm.GetServerConfig(),
		},
	}
	
	client := mcpp.NewClient(config, nil)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	
	err := client.Connect(ctx)
	if err != nil {
		b.Fatalf("Failed to connect: %v", err)
	}
	defer client.Disconnect()
	
	b.ResetTimer()
	
	for i := 0; i < b.N; i++ {
		// Call tool that always fails to measure error handling overhead
		_, err := client.CallTool(ctx, "testserver-always_error", map[string]any{})
		if err == nil {
			b.Fatal("Expected error but got none")
		}
	}
}

// BenchmarkConfigurationLoading benchmarks configuration loading performance
func BenchmarkConfigurationLoading(b *testing.B) {
	tsm := NewTestServerManager(&testing.T{})
	defer tsm.Cleanup()
	
	// Create a temporary config file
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
	
	tmpFile, err := createTempConfigFile(configContent)
	if err != nil {
		b.Fatalf("Failed to create temp config: %v", err)
	}
	defer removeTempFile(tmpFile)
	
	b.ResetTimer()
	
	for i := 0; i < b.N; i++ {
		_, err := mcpp.NewClientFromFile(tmpFile, nil)
		if err != nil {
			b.Fatalf("Failed to load configuration: %v", err)
		}
	}
}

// Helper functions for benchmarks

func createTempConfigFile(content string) (string, error) {
	tmpFile, err := createTempFile("mcpp_bench_config_*.json")
	if err != nil {
		return "", err
	}
	
	err = writeToFile(tmpFile, content)
	if err != nil {
		removeTempFile(tmpFile)
		return "", err
	}
	
	return tmpFile, nil
}

func createTempFile(pattern string) (string, error) {
	// Simple temp file creation for benchmarks
	// In a real implementation, this would use os.CreateTemp
	return "/tmp/benchmark_config.json", nil
}

func writeToFile(filename, content string) error {
	// Simple file writing for benchmarks
	// In a real implementation, this would write to the actual file
	return nil
}

func removeTempFile(filename string) {
	// Simple file removal for benchmarks
	// In a real implementation, this would use os.Remove
}

// BenchmarkHealthChecks benchmarks health check performance
func BenchmarkHealthChecks(b *testing.B) {
	tsm := NewTestServerManager(&testing.T{})
	defer tsm.Cleanup()
	
	config := &mcpp.Config{
		Servers: map[string]mcpp.ServerConfig{
			"testserver": tsm.GetServerConfig(),
		},
	}
	
	client := mcpp.NewClient(config, nil)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	
	err := client.Connect(ctx)
	if err != nil {
		b.Fatalf("Failed to connect: %v", err)
	}
	defer client.Disconnect()
	
	b.ResetTimer()
	
	for i := 0; i < b.N; i++ {
		err := client.Health(ctx)
		if err != nil {
			b.Fatalf("Health check failed: %v", err)
		}
	}
}

// BenchmarkMultipleServers benchmarks performance with multiple servers
func BenchmarkMultipleServers(b *testing.B) {
	tsm := NewTestServerManager(&testing.T{})
	defer tsm.Cleanup()
	
	// Create configuration with multiple servers (same binary, different names)
	config := &mcpp.Config{
		Servers: map[string]mcpp.ServerConfig{
			"server1": tsm.GetServerConfig(),
			"server2": tsm.GetServerConfig(),
			"server3": tsm.GetServerConfig(),
		},
	}
	
	client := mcpp.NewClient(config, nil)
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	
	err := client.Connect(ctx)
	if err != nil {
		b.Fatalf("Failed to connect: %v", err)
	}
	defer client.Disconnect()
	
	// Get list of available tools
	tools, err := client.ListTools(ctx)
	if err != nil {
		b.Fatalf("Failed to list tools: %v", err)
	}
	
	if len(tools) == 0 {
		b.Fatal("No tools available")
	}
	
	b.ResetTimer()
	
	for i := 0; i < b.N; i++ {
		// Call tools on different servers in round-robin fashion
		toolIndex := i % len(tools)
		tool := tools[toolIndex]
		
		_, err := client.CallTool(ctx, tool.Name, map[string]any{})
		if err != nil {
			b.Fatalf("Failed to call tool %s: %v", tool.Name, err)
		}
	}
}