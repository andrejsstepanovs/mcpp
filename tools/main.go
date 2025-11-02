//go:build testserver
// +build testserver

// Package main provides a comprehensive MCP test server for integration testing.
// This server is isolated from the main library dependencies and should only be
// used for testing purposes.
//
// To build and run the test server:
//   go build -tags testserver -o test-server ./tools/
//   ./test-server
//
// The server provides various tools for testing different scenarios:
// - Basic tools: current_time, echo, random_number
// - Parameterized tools: calculator, json_processor
// - Error testing tools: always_error, conditional_error, delay
// - Edge case tools: large_output, get_env, content_type_test
package main

import (
  "context"
  "encoding/json"
  "fmt"
  "math/rand"
  "os"
  "strconv"
  "strings"
  "time"
  "github.com/mark3labs/mcp-go/mcp"
  "github.com/mark3labs/mcp-go/server"
)

func main() {
  s := server.NewMCPServer("Enhanced Test MCP Server", "1.0.0")
  
  // Add comprehensive tool examples for testing
  addBasicTools(s)
  addParameterizedTools(s)
  addErrorTestingTools(s)
  addEdgeCaseTools(s)
  
  server.ServeStdio(s)
}

// addBasicTools adds simple tools for basic functionality testing
func addBasicTools(s *server.MCPServer) {
  // Current time tool
  currentTimeTool := mcp.NewTool("current_time", 
    mcp.WithDescription("Get current time in RFC3339 format"))
  s.AddTool(currentTimeTool, func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
    return mcp.NewToolResultText(time.Now().Format(time.RFC3339)), nil
  })
  
  // Echo tool
  echoTool := mcp.NewTool("echo",
    mcp.WithDescription("Echo back the provided message"),
    mcp.WithString("message", mcp.Required(), mcp.Description("Message to echo back")))
  s.AddTool(echoTool, func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
    args, ok := req.Params.Arguments.(map[string]any)
    if !ok {
      return nil, fmt.Errorf("invalid arguments format")
    }
    message, ok := args["message"].(string)
    if !ok {
      return nil, fmt.Errorf("message parameter is required and must be a string")
    }
    return mcp.NewToolResultText(fmt.Sprintf("Echo: %s", message)), nil
  })
  
  // Random number generator
  randomTool := mcp.NewTool("random_number",
    mcp.WithDescription("Generate a random number between min and max"),
    mcp.WithNumber("min", mcp.Description("Minimum value (default: 0)")),
    mcp.WithNumber("max", mcp.Description("Maximum value (default: 100)")))
  s.AddTool(randomTool, func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
    args, ok := req.Params.Arguments.(map[string]any)
    if !ok {
      return nil, fmt.Errorf("invalid arguments format")
    }
    min := 0.0
    max := 100.0
    
    if minVal, ok := args["min"].(float64); ok {
      min = minVal
    }
    if maxVal, ok := args["max"].(float64); ok {
      max = maxVal
    }
    
    if min >= max {
      return nil, fmt.Errorf("min value must be less than max value")
    }
    
    result := min + rand.Float64()*(max-min)
    return mcp.NewToolResultText(fmt.Sprintf("%.2f", result)), nil
  })
}

// addParameterizedTools adds tools with various parameter types for testing
func addParameterizedTools(s *server.MCPServer) {
  // Calculator tool with multiple operations
  calcTool := mcp.NewTool("calculator",
    mcp.WithDescription("Perform basic arithmetic operations"),
    mcp.WithString("operation", mcp.Required(), mcp.Description("Operation: add, subtract, multiply, divide")),
    mcp.WithNumber("a", mcp.Required(), mcp.Description("First number")),
    mcp.WithNumber("b", mcp.Required(), mcp.Description("Second number")))
  s.AddTool(calcTool, func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
    args, ok := req.Params.Arguments.(map[string]any)
    if !ok {
      return nil, fmt.Errorf("invalid arguments format")
    }
    operation, ok := args["operation"].(string)
    if !ok {
      return nil, fmt.Errorf("operation parameter is required")
    }
    
    a, ok := args["a"].(float64)
    if !ok {
      return nil, fmt.Errorf("parameter 'a' is required and must be a number")
    }
    
    b, ok := args["b"].(float64)
    if !ok {
      return nil, fmt.Errorf("parameter 'b' is required and must be a number")
    }
    
    var result float64
    switch strings.ToLower(operation) {
    case "add":
      result = a + b
    case "subtract":
      result = a - b
    case "multiply":
      result = a * b
    case "divide":
      if b == 0 {
        return nil, fmt.Errorf("division by zero is not allowed")
      }
      result = a / b
    default:
      return nil, fmt.Errorf("unsupported operation: %s. Supported: add, subtract, multiply, divide", operation)
    }
    
    return mcp.NewToolResultText(fmt.Sprintf("%.2f", result)), nil
  })
  
  // JSON processor tool
  jsonTool := mcp.NewTool("json_processor",
    mcp.WithDescription("Process JSON data and extract values"),
    mcp.WithString("json_data", mcp.Required(), mcp.Description("JSON string to process")),
    mcp.WithString("key", mcp.Required(), mcp.Description("Key to extract from JSON")))
  s.AddTool(jsonTool, func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
    args, ok := req.Params.Arguments.(map[string]any)
    if !ok {
      return nil, fmt.Errorf("invalid arguments format")
    }
    jsonData, ok := args["json_data"].(string)
    if !ok {
      return nil, fmt.Errorf("json_data parameter is required")
    }
    
    key, ok := args["key"].(string)
    if !ok {
      return nil, fmt.Errorf("key parameter is required")
    }
    
    var data map[string]interface{}
    if err := json.Unmarshal([]byte(jsonData), &data); err != nil {
      return nil, fmt.Errorf("invalid JSON data: %v", err)
    }
    
    value, exists := data[key]
    if !exists {
      return nil, fmt.Errorf("key '%s' not found in JSON data", key)
    }
    
    result, _ := json.Marshal(value)
    return mcp.NewToolResultText(string(result)), nil
  })
}

// addErrorTestingTools adds tools specifically for testing error scenarios
func addErrorTestingTools(s *server.MCPServer) {
  // Tool that always fails
  errorTool := mcp.NewTool("always_error",
    mcp.WithDescription("Tool that always returns an error for testing error handling"))
  s.AddTool(errorTool, func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
    return nil, fmt.Errorf("this tool always fails as expected")
  })
  
  // Tool that fails conditionally
  conditionalErrorTool := mcp.NewTool("conditional_error",
    mcp.WithDescription("Tool that fails when 'should_fail' parameter is true"),
    mcp.WithBoolean("should_fail", mcp.Description("Whether the tool should fail (default: false)")))
  s.AddTool(conditionalErrorTool, func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
    args, ok := req.Params.Arguments.(map[string]any)
    if !ok {
      return nil, fmt.Errorf("invalid arguments format")
    }
    shouldFail := false
    if val, ok := args["should_fail"].(bool); ok {
      shouldFail = val
    }
    
    if shouldFail {
      return nil, fmt.Errorf("tool failed as requested")
    }
    
    return mcp.NewToolResultText("Tool executed successfully"), nil
  })
  
  // Tool with configurable delay for timeout testing
  delayTool := mcp.NewTool("delay",
    mcp.WithDescription("Tool that waits for specified duration before responding"),
    mcp.WithNumber("seconds", mcp.Description("Number of seconds to wait (default: 1)")))
  s.AddTool(delayTool, func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
    args, ok := req.Params.Arguments.(map[string]any)
    if !ok {
      return nil, fmt.Errorf("invalid arguments format")
    }
    seconds := 1.0
    if val, ok := args["seconds"].(float64); ok {
      seconds = val
    }
    
    if seconds < 0 {
      return nil, fmt.Errorf("delay cannot be negative")
    }
    
    // Check for context cancellation during delay
    timer := time.NewTimer(time.Duration(seconds * float64(time.Second)))
    defer timer.Stop()
    
    select {
    case <-ctx.Done():
      return nil, ctx.Err()
    case <-timer.C:
      return mcp.NewToolResultText(fmt.Sprintf("Waited for %.1f seconds", seconds)), nil
    }
  })
}

// addEdgeCaseTools adds tools for testing edge cases and special scenarios
func addEdgeCaseTools(s *server.MCPServer) {
  // Tool with large output
  largeTool := mcp.NewTool("large_output",
    mcp.WithDescription("Generate large text output for testing"),
    mcp.WithNumber("size_kb", mcp.Description("Size of output in KB (default: 10, max: 100)")))
  s.AddTool(largeTool, func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
    args, ok := req.Params.Arguments.(map[string]any)
    if !ok {
      return nil, fmt.Errorf("invalid arguments format")
    }
    sizeKB := 10.0
    if val, ok := args["size_kb"].(float64); ok {
      sizeKB = val
    }
    
    if sizeKB > 100 {
      sizeKB = 100 // Limit to prevent excessive memory usage
    }
    if sizeKB < 1 {
      sizeKB = 1
    }
    
    // Generate text of approximately the requested size
    text := strings.Repeat("This is a test line for generating large output. ", int(sizeKB*20))
    return mcp.NewToolResultText(text), nil
  })
  
  // Tool with environment variable access
  envTool := mcp.NewTool("get_env",
    mcp.WithDescription("Get environment variable value"),
    mcp.WithString("var_name", mcp.Required(), mcp.Description("Environment variable name")))
  s.AddTool(envTool, func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
    args, ok := req.Params.Arguments.(map[string]any)
    if !ok {
      return nil, fmt.Errorf("invalid arguments format")
    }
    varName, ok := args["var_name"].(string)
    if !ok {
      return nil, fmt.Errorf("var_name parameter is required")
    }
    
    value := os.Getenv(varName)
    if value == "" {
      return mcp.NewToolResultText(fmt.Sprintf("Environment variable '%s' is not set or empty", varName)), nil
    }
    
    return mcp.NewToolResultText(value), nil
  })
  
  // Tool that returns different content types
  contentTypeTool := mcp.NewTool("content_type_test",
    mcp.WithDescription("Return different content types for testing"),
    mcp.WithString("type", mcp.Required(), mcp.Description("Content type: text, json, number")),
    mcp.WithString("value", mcp.Description("Value to return (optional)")))
  s.AddTool(contentTypeTool, func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
    args, ok := req.Params.Arguments.(map[string]any)
    if !ok {
      return nil, fmt.Errorf("invalid arguments format")
    }
    contentType, ok := args["type"].(string)
    if !ok {
      return nil, fmt.Errorf("type parameter is required")
    }
    
    value := "test_value"
    if val, ok := args["value"].(string); ok {
      value = val
    }
    
    switch strings.ToLower(contentType) {
    case "text":
      return mcp.NewToolResultText(value), nil
    case "json":
      jsonData := map[string]interface{}{
        "message": value,
        "timestamp": time.Now().Unix(),
        "type": "json_response",
      }
      jsonBytes, _ := json.Marshal(jsonData)
      return mcp.NewToolResultText(string(jsonBytes)), nil
    case "number":
      if num, err := strconv.ParseFloat(value, 64); err == nil {
        return mcp.NewToolResultText(fmt.Sprintf("%.2f", num)), nil
      }
      return mcp.NewToolResultText("42.00"), nil
    default:
      return nil, fmt.Errorf("unsupported content type: %s. Supported: text, json, number", contentType)
    }
  })
}
