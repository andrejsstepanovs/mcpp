# MCP Test Server

This directory contains a comprehensive MCP test server used for integration testing of the MCPP library. The test server is isolated from the main library dependencies to prevent contamination.

## Building and Running

The test server uses build constraints to ensure it's only built when explicitly requested:

```bash
# Build the test server
go build -tags testserver -o test-server ./tools/

# Run the test server
./test-server
```

## Dependencies

The test server has its own `go.mod` file with dependencies that are separate from the main library:

- `github.com/mark3labs/mcp-go` - MCP server implementation

## Available Tools

The test server provides comprehensive tools for testing various scenarios:

### Basic Tools
- **current_time**: Returns current time in RFC3339 format
- **echo**: Echoes back the provided message
- **random_number**: Generates random numbers between min/max values

### Parameterized Tools
- **calculator**: Performs basic arithmetic operations (add, subtract, multiply, divide)
- **json_processor**: Processes JSON data and extracts values by key

### Error Testing Tools
- **always_error**: Always returns an error for testing error handling
- **conditional_error**: Fails when `should_fail` parameter is true
- **delay**: Waits for specified duration before responding (useful for timeout testing)

### Edge Case Tools
- **large_output**: Generates large text output for testing (configurable size)
- **get_env**: Retrieves environment variable values
- **content_type_test**: Returns different content types (text, json, number)

## Usage in Tests

The test server is designed to be used in integration tests:

```go
// Example integration test usage
func TestIntegration(t *testing.T) {
    // Start test server process
    cmd := exec.Command("go", "run", "-tags", "testserver", "./tools/main.go")
    cmd.Stdin = stdin
    cmd.Stdout = stdout
    cmd.Stderr = stderr
    
    // ... test MCP communication
}
```

## Build Constraints

The test server uses the `testserver` build tag to ensure it's only compiled when explicitly requested. This prevents the test server dependencies from affecting the main library.

## Architecture

The test server is structured to provide:

1. **Comprehensive Coverage**: Tools covering all major MCP functionality
2. **Error Scenarios**: Tools specifically designed to test error handling
3. **Edge Cases**: Tools for testing timeouts, large outputs, and special conditions
4. **Isolation**: Separate module to prevent dependency contamination