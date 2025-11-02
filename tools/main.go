package main

import (
  "context"
  "time"
  "github.com/mark3labs/mcp-go/mcp"
  "github.com/mark3labs/mcp-go/server"
)

func main() {
  s := server.NewMCPServer("Test MCP", "1.0.0")
  tool := mcp.NewTool("current_time", mcp.WithDescription("Get current time"))
  s.AddTool(tool, func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
    return mcp.NewToolResultText(time.Now().Format(time.RFC3339)), nil
  })
  server.ServeStdio(s)
}
