// Package mcpp provides a comprehensive Model Context Protocol (MCP) client library for Go.
//
// MCPP enables Go applications to connect to and interact with MCP servers through a clean,
// high-level API. It supports multiple usage patterns, from simple single-server connections
// to advanced multi-server management with session pooling and health monitoring.
//
// # Key Features
//
//   - Multi-server management with automatic session pooling
//   - Structured error handling with detailed context
//   - Configurable logging and health monitoring
//   - Tool integration with LiteLLM for AI model interactions
//   - Flexible configuration from files or programmatic setup
//   - Built-in retry policies and timeout handling
//
// # Basic Usage
//
// For simple use cases, create a Client to connect to one or more MCP servers:
//
//	client, err := mcpp.NewClientFromFile("config.json", nil)
//	if err != nil {
//		log.Fatal(err)
//	}
//
//	ctx := context.Background()
//	if err := client.Connect(ctx); err != nil {
//		log.Fatal(err)
//	}
//	defer client.Disconnect()
//
//	tools, err := client.ListTools(ctx)
//	if err != nil {
//		log.Fatal(err)
//	}
//
//	result, err := client.CallTool(ctx, "server-tool", map[string]any{
//		"param": "value",
//	})
//
// # Advanced Usage
//
// For advanced scenarios requiring runtime server management, use the Manager interface:
//
//	manager, err := mcpp.NewManagerFromFile("config.json", nil)
//	if err != nil {
//		log.Fatal(err)
//	}
//
//	ctx := context.Background()
//	if err := manager.Start(ctx); err != nil {
//		log.Fatal(err)
//	}
//	defer manager.Stop()
//
//	// Add servers at runtime
//	err = manager.AddServer("new_server", mcpp.ServerConfig{
//		Transport: "stdio",
//		Command:   "python",
//		Args:      []string{"server.py"},
//	})
//
//	result, err := manager.CallTool(ctx, "new_server", "tool_name", args)
//
// # Configuration
//
// MCPP supports both file-based and programmatic configuration. Configuration includes
// server definitions, global settings, and logging options:
//
//	config := &mcpp.Config{
//		Servers: map[string]mcpp.ServerConfig{
//			"my_server": {
//				Transport: "stdio",
//				Command:   "python",
//				Args:      []string{"server.py"},
//				Timeout:   &timeout,
//			},
//		},
//		Global: mcpp.GlobalConfig{
//			DefaultTimeout: 30 * time.Second,
//			HealthCheck:    true,
//		},
//	}
//
// # Error Handling
//
// MCPP provides structured error types with detailed context:
//
//	if err != nil {
//		if mcpErr, ok := err.(*mcpp.MCPError); ok {
//			switch mcpErr.Type {
//			case mcpp.ErrorTypeConnection:
//				// Handle connection errors
//			case mcpp.ErrorTypeTimeout:
//				// Handle timeout errors
//			}
//		}
//	}
//
// # Tool Name Format
//
// Tools are automatically namespaced with their server name to avoid conflicts:
//   - Original tool: "echo"
//   - Namespaced tool: "my_server-echo"
//
// The Manager interface allows calling tools by explicit server and tool name,
// while the Client interface uses the namespaced format.
//
// # Health Monitoring
//
// Built-in health monitoring helps ensure reliable connections:
//
//	// Check overall health
//	if err := client.Health(ctx); err != nil {
//		log.Printf("Health check failed: %v", err)
//	}
//
//	// Get detailed statistics
//	stats := client.GetStats()
//	for serverName, stat := range stats {
//		fmt.Printf("Server %s: %d calls, %d errors\n",
//			serverName, stat.ToolCallCount, stat.ErrorCount)
//	}
//
// For more examples and detailed documentation, see the README.md file and
// individual type and function documentation.
package mcpp