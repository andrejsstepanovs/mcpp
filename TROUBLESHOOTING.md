# MCPP Troubleshooting Guide

This guide helps you diagnose and resolve common issues when using the MCPP library.

## Table of Contents

- [Common Issues](#common-issues)
- [Configuration Problems](#configuration-problems)
- [Connection Issues](#connection-issues)
- [Tool Execution Problems](#tool-execution-problems)
- [Performance Issues](#performance-issues)
- [Debugging Tips](#debugging-tips)
- [FAQ](#faq)

## Common Issues

### Server Not Starting

**Symptoms:**
- Error: "Failed to connect to server"
- Error: "Session creation failed"
- Server process exits immediately

**Possible Causes & Solutions:**

1. **Incorrect Command Path**
   ```go
   // Check if the command exists and is executable
   serverConfig := mcpp.ServerConfig{
       Transport: "stdio",
       Command:   "/full/path/to/server", // Use absolute path
       Args:      []string{"--verbose"},
   }
   ```

2. **Missing Dependencies**
   - Ensure the server's runtime dependencies are installed
   - Check if Python/Node.js/etc. is available in PATH
   - Verify required packages are installed

3. **Permission Issues**
   ```bash
   # Make sure the server executable has proper permissions
   chmod +x /path/to/server
   ```

4. **Working Directory Problems**
   ```go
   serverConfig := mcpp.ServerConfig{
       Transport:  "stdio",
       Command:    "python",
       Args:       []string{"server.py"},
       WorkingDir: "/path/to/server/directory", // Set correct working directory
   }
   ```

### Connection Timeouts

**Symptoms:**
- Error: "Connection timeout"
- Long delays before errors
- Intermittent connection failures

**Solutions:**

1. **Increase Timeout Values**
   ```go
   timeout := 60 * time.Second
   serverConfig := mcpp.ServerConfig{
       Transport: "stdio",
       Command:   "slow-server",
       Timeout:   &timeout, // Increase timeout for slow servers
   }
   ```

2. **Configure Global Timeouts**
   ```json
   {
     "global": {
       "defaultTimeout": "60s",
       "healthCheckInterval": "60s"
     }
   }
   ```

3. **Check Server Startup Time**
   - Some servers take time to initialize
   - Monitor server logs for startup completion
   - Consider using health checks to verify readiness

### Tool Call Failures

**Symptoms:**
- Error: "Tool not found"
- Error: "Invalid tool arguments"
- Tools return unexpected results

**Solutions:**

1. **Verify Tool Names**
   ```go
   // List available tools first
   tools, err := client.ListTools(ctx)
   if err != nil {
       log.Fatal(err)
   }
   
   for _, tool := range tools {
       fmt.Printf("Available tool: %s\n", tool.Name)
   }
   ```

2. **Check Tool Arguments**
   ```go
   // Inspect tool schema before calling
   for _, tool := range tools {
       if tool.Name == "server-mytool" {
           fmt.Printf("Tool schema: %+v\n", tool.InputSchema)
       }
   }
   ```

3. **Use Correct Tool Name Format**
   ```go
   // Client interface uses namespaced names
   result, err := client.CallTool(ctx, "server-toolname", args)
   
   // Manager interface uses separate server and tool names
   result, err := manager.CallTool(ctx, "server", "toolname", args)
   ```

## Configuration Problems

### Invalid Configuration File

**Error Messages:**
- "Configuration validation failed"
- "Invalid server name"
- "Unsupported transport"

**Common Issues:**

1. **Server Names with Hyphens**
   ```json
   {
     "servers": {
       "my-server": {  // ❌ Invalid: contains hyphen
         "transport": "stdio",
         "command": "server"
       },
       "my_server": {  // ✅ Valid: uses underscore
         "transport": "stdio", 
         "command": "server"
       }
     }
   }
   ```

2. **Missing Required Fields**
   ```json
   {
     "servers": {
       "myserver": {
         "transport": "stdio",  // ✅ Required
         "command": "server"    // ✅ Required
       }
     }
   }
   ```

3. **Invalid JSON Syntax**
   ```bash
   # Validate JSON syntax
   cat config.json | python -m json.tool
   ```

### Environment Variable Configuration

**Loading from Environment:**
```bash
# Set environment variables for configuration
export MCP_SERVER_MYSERVER_TRANSPORT=stdio
export MCP_SERVER_MYSERVER_COMMAND=python
export MCP_SERVER_MYSERVER_ARGS="server.py,--verbose"
```

**Programmatic Configuration:**
```go
config := &mcpp.Config{
    Servers: map[string]mcpp.ServerConfig{
        "myserver": {
            Transport: "stdio",
            Command:   os.Getenv("SERVER_COMMAND"),
            Args:      strings.Split(os.Getenv("SERVER_ARGS"), ","),
        },
    },
}
```

## Connection Issues

### Process Management Problems

**Symptoms:**
- Zombie processes
- Resource leaks
- "Too many open files" errors

**Solutions:**

1. **Proper Cleanup**
   ```go
   client, err := mcpp.NewClientFromFile("config.json", nil)
   if err != nil {
       log.Fatal(err)
   }
   
   // Always clean up resources
   defer func() {
       if err := client.Disconnect(); err != nil {
           log.Printf("Cleanup error: %v", err)
       }
   }()
   ```

2. **Monitor Process Health**
   ```go
   // Regular health checks
   ticker := time.NewTicker(30 * time.Second)
   defer ticker.Stop()
   
   go func() {
       for range ticker.C {
           if err := client.Health(ctx); err != nil {
               log.Printf("Health check failed: %v", err)
               // Consider reconnection logic
           }
       }
   }()
   ```

3. **Handle Context Cancellation**
   ```go
   ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
   defer cancel()
   
   result, err := client.CallTool(ctx, "server-tool", args)
   if err != nil {
       if ctx.Err() == context.DeadlineExceeded {
           log.Printf("Tool call timed out")
       }
   }
   ```

### Network and I/O Issues

**Symptoms:**
- "Broken pipe" errors
- "Connection reset by peer"
- Intermittent communication failures

**Solutions:**

1. **Implement Retry Logic**
   ```go
   retryPolicy := &mcpp.RetryPolicy{
       MaxAttempts:   3,
       InitialDelay:  100 * time.Millisecond,
       MaxDelay:      5 * time.Second,
       BackoffFactor: 2.0,
       RetryableErrors: []mcpp.ErrorType{
           mcpp.ErrorTypeConnection,
           mcpp.ErrorTypeTimeout,
       },
   }
   
   serverConfig.RetryPolicy = retryPolicy
   ```

2. **Monitor Connection Status**
   ```go
   if !client.IsConnected() {
       log.Printf("Client disconnected, attempting reconnection...")
       if err := client.Connect(ctx); err != nil {
           log.Printf("Reconnection failed: %v", err)
       }
   }
   ```

## Tool Execution Problems

### Schema Validation Issues

**Error:** "Invalid tool arguments"

**Debugging Steps:**

1. **Inspect Tool Schema**
   ```go
   tools, _ := client.ListTools(ctx)
   for _, tool := range tools {
       if tool.Name == "problematic-tool" {
           schemaJSON, _ := json.MarshalIndent(tool.InputSchema, "", "  ")
           fmt.Printf("Tool schema:\n%s\n", schemaJSON)
       }
   }
   ```

2. **Validate Arguments**
   ```go
   args := map[string]any{
       "required_param": "value",
       "optional_param": 42,
   }
   
   // Log arguments before calling
   argsJSON, _ := json.MarshalIndent(args, "", "  ")
   log.Printf("Calling tool with args:\n%s", argsJSON)
   
   result, err := client.CallTool(ctx, "server-tool", args)
   ```

### Tool Response Issues

**Symptoms:**
- Empty responses
- Malformed content
- Unexpected error flags

**Debugging:**

1. **Check Tool Result Details**
   ```go
   result, err := client.CallTool(ctx, "server-tool", args)
   if err != nil {
       log.Printf("Tool call error: %v", err)
       return
   }
   
   log.Printf("Tool result: IsError=%v, Duration=%v", result.IsError, result.Duration)
   log.Printf("Content: %+v", result.Content)
   log.Printf("Metadata: %+v", result.Metadata)
   ```

2. **Enable Server Logging**
   ```go
   serverConfig := mcpp.ServerConfig{
       Transport: "stdio",
       Command:   "python",
       Args:      []string{"server.py", "--verbose", "--debug"},
       Env: map[string]string{
           "DEBUG": "1",
           "LOG_LEVEL": "debug",
       },
   }
   ```

## Performance Issues

### Slow Tool Calls

**Symptoms:**
- High latency
- Timeouts on complex operations
- Poor throughput

**Optimization Strategies:**

1. **Connection Pooling**
   ```go
   // Use Manager for better session management
   manager, err := mcpp.NewManagerFromFile("config.json", logger)
   if err != nil {
       log.Fatal(err)
   }
   
   // Manager automatically pools connections
   ctx := context.Background()
   if err := manager.Start(ctx); err != nil {
       log.Fatal(err)
   }
   ```

2. **Concurrent Tool Calls**
   ```go
   // Use goroutines for parallel tool calls
   var wg sync.WaitGroup
   results := make(chan *mcpp.ToolResult, len(tools))
   
   for _, toolName := range toolNames {
       wg.Add(1)
       go func(name string) {
           defer wg.Done()
           result, err := client.CallTool(ctx, name, args)
           if err != nil {
               log.Printf("Tool %s failed: %v", name, err)
               return
           }
           results <- result
       }(toolName)
   }
   
   wg.Wait()
   close(results)
   ```

3. **Monitor Performance**
   ```go
   // Get session statistics
   if statsClient, ok := client.(*mcpp.DefaultClient); ok {
       stats := statsClient.GetStats()
       for serverName, stat := range stats {
           log.Printf("Server %s: avg latency=%v, calls=%d, errors=%d",
               serverName, stat.AverageLatency, stat.ToolCallCount, stat.ErrorCount)
       }
   }
   ```

### Memory Usage

**High Memory Consumption:**

1. **Limit Session Count**
   ```json
   {
     "global": {
       "maxSessions": 5,
       "sessionIdleTimeout": "5m"
     }
   }
   ```

2. **Clean Up Resources**
   ```go
   // Explicitly close unused sessions
   if manager, ok := client.(*mcpp.DefaultManager); ok {
       err := manager.RemoveServer("unused_server")
       if err != nil {
           log.Printf("Failed to remove server: %v", err)
       }
   }
   ```

## Debugging Tips

### Enable Debug Logging

```go
// Create logger with debug level
logger := mcpp.NewLogger(mcpp.LoggingConfig{
    Level:  "debug",
    Format: "json",
    Output: "debug.log",
})

client := mcpp.NewClient(config, logger)
```

### Use Structured Logging

```go
logger.Info("Tool call started",
    mcpp.ServerField("myserver"),
    mcpp.ToolField("echo"),
    mcpp.DurationField(time.Since(start)))
```

### Monitor System Resources

```bash
# Monitor process count
ps aux | grep -c "your-server-command"

# Monitor file descriptors
lsof -p $(pgrep -f "your-app") | wc -l

# Monitor memory usage
top -p $(pgrep -f "your-app")
```

### Test with Simple Tools

```go
// Start with basic tools to verify connectivity
result, err := client.CallTool(ctx, "server-echo", map[string]any{
    "message": "test",
})
if err != nil {
    log.Printf("Basic connectivity test failed: %v", err)
}
```

## FAQ

### Q: Can I use multiple transport types simultaneously?

A: Currently, MCPP only supports stdio transport. HTTP/SSE support is planned for future releases. You can configure multiple servers, but they all use stdio transport.

### Q: How do I handle server crashes gracefully?

A: Use health checks and implement retry logic:

```go
// Enable health checking
config.Global.HealthCheck = true
config.Global.HealthCheckInterval = 30 * time.Second

// Implement retry policy
retryPolicy := mcpp.DefaultRetryPolicy()
serverConfig.RetryPolicy = retryPolicy

// Monitor health and reconnect
if err := client.Health(ctx); err != nil {
    log.Printf("Health check failed, reconnecting...")
    client.Disconnect()
    client.Connect(ctx)
}
```

### Q: What's the difference between Client and Manager interfaces?

A: 
- **Client**: Simplified interface for basic use cases, automatic tool namespacing
- **Manager**: Advanced interface with runtime server management, explicit server targeting

Use Client for simple applications, Manager for complex scenarios requiring dynamic server management.

### Q: How do I debug tool schema issues?

A: Inspect the tool schema and validate your arguments:

```go
tools, _ := client.ListTools(ctx)
for _, tool := range tools {
    fmt.Printf("Tool: %s\n", tool.Name)
    fmt.Printf("Description: %s\n", tool.Description)
    
    if schema, ok := tool.InputSchema["properties"].(map[string]any); ok {
        for param, details := range schema {
            fmt.Printf("  Parameter: %s -> %+v\n", param, details)
        }
    }
}
```

### Q: Can I use MCPP in a web server?

A: Yes, but be careful with resource management:

```go
// Create a global manager for the web server
var mcpManager mcpp.Manager

func init() {
    var err error
    mcpManager, err = mcpp.NewManagerFromFile("config.json", logger)
    if err != nil {
        log.Fatal(err)
    }
    
    ctx := context.Background()
    if err := mcpManager.Start(ctx); err != nil {
        log.Fatal(err)
    }
}

// Use in HTTP handlers
func toolHandler(w http.ResponseWriter, r *http.Request) {
    ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
    defer cancel()
    
    result, err := mcpManager.CallTool(ctx, "server", "tool", args)
    // Handle result...
}

// Clean up on shutdown
func shutdown() {
    mcpManager.Stop()
}
```

### Q: How do I handle large tool outputs?

A: Monitor memory usage and consider streaming for large responses:

```go
result, err := client.CallTool(ctx, "server-large-tool", args)
if err != nil {
    return err
}

// Check result size
if len(result.Content) > 1000000 { // 1MB
    log.Printf("Large result received: %d bytes", len(result.Content))
    // Consider processing in chunks
}
```

### Q: What's the best way to test MCP integrations?

A: Use the provided test server and create integration tests:

```go
func TestMCPIntegration(t *testing.T) {
    // Use test server from tools/ directory
    config := &mcpp.Config{
        Servers: map[string]mcpp.ServerConfig{
            "test": {
                Transport: "stdio",
                Command:   "go",
                Args:      []string{"run", "-tags", "testserver", "./tools/main.go"},
            },
        },
    }
    
    client := mcpp.NewClient(config, mcpp.NewNoOpLogger())
    
    ctx := context.Background()
    err := client.Connect(ctx)
    require.NoError(t, err)
    defer client.Disconnect()
    
    // Test basic functionality
    tools, err := client.ListTools(ctx)
    require.NoError(t, err)
    require.NotEmpty(t, tools)
    
    // Test tool call
    result, err := client.CallTool(ctx, "test-echo", map[string]any{
        "message": "test",
    })
    require.NoError(t, err)
    require.False(t, result.IsError)
}
```

For more specific issues not covered here, please check the [GitHub Issues](https://github.com/andrejsstepanovs/mcpp/issues) or create a new issue with detailed information about your problem.