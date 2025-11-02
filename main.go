package mcpp

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

var (
	mcpSystem *MCPSystem
	mcpOnce   sync.Once
)

func GetMCPSystem() (*MCPSystem, error) {
	var err error
	mcpOnce.Do(func() {
		//log.Printf("MCP: Creating singleton MCPSystem instance")
		// directory from where binary is called from
		ex, execErr := os.Executable()
		if execErr != nil {
			err = fmt.Errorf("failed to get executable path: %w", execErr)
			return
		}
		exPath := filepath.Dir(ex)

		mcpSystem = NewMCPSystem()
		err = mcpSystem.Load([]string{exPath, filepath.Join(exPath, "..")})
	})

	if err != nil {
		return nil, err
	}
	return mcpSystem, nil
}

// CloseMCPSystem closes all active MCP sessions - call this on application shutdown
func CloseMCPSystem() {
	if mcpSystem != nil {
		mcpSystem.Close()
	}
}
