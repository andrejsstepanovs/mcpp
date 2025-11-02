package mcpp

import (
	"context"
	"fmt"
	"log"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/andrejsstepanovs/go-litellm/common"
	"github.com/andrejsstepanovs/go-litellm/mcp"
	"github.com/andrejsstepanovs/go-litellm/response"
)

const file = ".mcp.json"

type MCPSystem struct {
	Config   Config
	sessions map[string]*StdioSession // serverName -> session
	mutex    sync.RWMutex
}

// NewMCPSystem creates a new MCPSystem with initialized session pool
func NewMCPSystem() *MCPSystem {
	return &MCPSystem{
		sessions: make(map[string]*StdioSession),
	}
}

func (m *MCPSystem) Load(directories []string) error {
	if len(m.Config.Servers) > 0 {
		return nil
	}

	for _, dir := range directories {
		fullPath := filepath.Join(dir, file)
		config, fileErr, marshalErr := LoadConfigFromFile(fullPath)
		if fileErr == nil && marshalErr == nil {
			m.Config = config
			return nil
		}
		if marshalErr != nil {
			return fmt.Errorf("failed to parse config from %s: %v", fullPath, marshalErr)
		}
	}

	log.Printf("%s file was not found in %v", file, directories)

	return nil
}

func (m *MCPSystem) AvailableTools() (mcp.AvailableTools, error) {
	var allTools mcp.AvailableTools
	for name, server := range m.Config.Servers {
		tools, err := m.getServerTools(name, server)
		if err != nil {
			return nil, err
		}
		allTools = append(allTools, tools...)
	}
	return allTools, nil
}

func (m *MCPSystem) CallTool(_ mcp.AvailableTool, call common.ToolCall) (response.ToolResponses, error) {
	serverName, toolName, err := parseToolName(call.Function.Name)
	if err != nil {
		return response.ToolResponses{}, err
	}

	server, exists := m.Config.Servers[serverName]
	if !exists {
		return response.ToolResponses{}, fmt.Errorf("server not found: %s", serverName)
	}

	return m.callToolOnServer(serverName, server, toolName, call.Function.Arguments)
}

func (m *MCPSystem) getServerTools(serverName string, server ServerConfig) (mcp.AvailableTools, error) {
	switch server.Transport {
	case "stdio":
		session, err := m.getOrCreateSession(serverName, server)
		if err != nil {
			return nil, err
		}

		if session.initResult.Capabilities.Tools == nil {
			return mcp.AvailableTools{}, nil
		}

		tools, err := session.ListTools()
		if err != nil {
			return nil, fmt.Errorf("failed to get tools list: %w", err)
		}

		return ConvertMCPTools(serverName, tools), nil
	case "http", "sse":
		return nil, fmt.Errorf("not implemented: %s", server.Transport)
	default:
		return nil, fmt.Errorf("unknown transport: %s", server.Transport)
	}
}

func (m *MCPSystem) callToolOnServer(serverName string, server ServerConfig, toolName string, args common.Arguments) (response.ToolResponses, error) {
	switch server.Transport {
	case "stdio":
		session, err := m.getOrCreateSession(serverName, server)
		if err != nil {
			return response.ToolResponses{}, err
		}

		result, err := session.CallTool(toolName, args)
		if err != nil {
			return response.ToolResponses{}, fmt.Errorf("tool call failed: %w", err)
		}

		return ConvertToolResponse(result), nil
	case "http", "sse":
		return response.ToolResponses{}, fmt.Errorf("not implemented: %s", server.Transport)
	default:
		return response.ToolResponses{}, fmt.Errorf("unknown transport: %s", server.Transport)
	}
}

func parseToolName(functionName string) (serverName, toolName string, err error) {
	parts := strings.Split(functionName, "-")
	if len(parts) < 2 {
		return "", "", fmt.Errorf("invalid tool name format: %s", functionName)
	}
	return parts[0], strings.Join(parts[1:], "-"), nil
}

// getOrCreateSession returns an existing session or creates a new one for the server
func (m *MCPSystem) getOrCreateSession(serverName string, server ServerConfig) (*StdioSession, error) {
	m.mutex.RLock()
	if session, exists := m.sessions[serverName]; exists {
		// Check if session is still alive
		if session.isAlive() {
			m.mutex.RUnlock()
			//log.Printf("MCP: Reusing existing session for server '%s'", serverName)
			return session, nil
		}
		// Session is dead, clean it up
		m.mutex.RUnlock()
		m.mutex.Lock()
		delete(m.sessions, serverName)
		m.mutex.Unlock()
	} else {
		m.mutex.RUnlock()
	}

	// Create new session
	transport := NewStdioTransport(server)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	session, err := transport.startSession(ctx)
	if err != nil {
		return nil, err
	}

	// Initialize the session
	_, err = session.Initialize()
	if err != nil {
		session.Close()
		return nil, fmt.Errorf("session initialization failed: %w", err)
	}

	// Store the session
	m.mutex.Lock()
	m.sessions[serverName] = session
	m.mutex.Unlock()

	return session, nil
}

// Close closes all active sessions
func (m *MCPSystem) Close() {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	for serverName, session := range m.sessions {
		session.Close()
		delete(m.sessions, serverName)
	}
}
