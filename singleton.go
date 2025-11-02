package mcpp

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sync"
)

var (
	globalClient  Client
	globalManager Manager
	globalOnce    sync.Once
)

// GetClient returns a global Client instance using the singleton pattern.
//
// This function provides backward compatibility with applications that expect
// a global MCP client instance. The client is automatically initialized with
// configuration loaded from standard locations (.mcp.json files or environment
// variables) and auto-connected on first use.
//
// For new applications, prefer using NewClient or NewClientFromFile for better
// control over configuration and lifecycle management.
//
// Returns the global Client instance or an error if initialization fails.
//
// Deprecated: Use NewClient or NewClientFromFile for better control and testability.
func GetClient() (Client, error) {
	var err error
	globalOnce.Do(func() {
		err = initializeGlobalInstances()
	})
	
	if err != nil {
		return nil, err
	}
	
	return globalClient, nil
}

// GetManager returns a global Manager instance using the singleton pattern.
//
// This function provides backward compatibility with applications that expect
// a global MCP manager instance. The manager is automatically initialized with
// configuration loaded from standard locations and auto-started on first use.
//
// For new applications, prefer using NewManager or NewManagerFromFile for better
// control over configuration and lifecycle management.
//
// Returns the global Manager instance or an error if initialization fails.
//
// Deprecated: Use NewManager or NewManagerFromFile for better control and testability.
func GetManager() (Manager, error) {
	var err error
	globalOnce.Do(func() {
		err = initializeGlobalInstances()
	})
	
	if err != nil {
		return nil, err
	}
	
	return globalManager, nil
}

// GetLegacyMCPSystem returns the legacy MCPSystem instance for backward compatibility
// Deprecated: Use GetClient() or GetManager() instead
func GetLegacyMCPSystem() (*MCPSystem, error) {
	log.Printf("WARNING: GetLegacyMCPSystem() is deprecated. Use GetClient() or GetManager() instead.")
	
	// For backward compatibility, we'll still return the old MCPSystem
	// but we should encourage migration to the new interfaces
	return getLegacyMCPSystem()
}

// CloseGlobalMCPSystem closes all global MCP instances and cleans up resources.
//
// This function properly shuts down both the global Client and Manager instances,
// ensuring all server connections are closed and resources are cleaned up. It also
// maintains backward compatibility by closing the legacy MCPSystem if it exists.
//
// This function should be called during application shutdown to ensure proper cleanup.
// It's safe to call multiple times and will not return errors for already-closed instances.
func CloseGlobalMCPSystem() {
	if globalClient != nil {
		if err := globalClient.Disconnect(); err != nil {
			GetGlobalLogger().Error("Failed to disconnect global client", Field{Key: "error", Value: err.Error()})
		}
	}
	
	if globalManager != nil {
		if err := globalManager.Stop(); err != nil {
			GetGlobalLogger().Error("Failed to stop global manager", Field{Key: "error", Value: err.Error()})
		}
	}
	
	// Also close the legacy system if it exists
	closeLegacyMCPSystem()
}

// Shutdown is an alias for CloseGlobalMCPSystem for backward compatibility
// Deprecated: Use CloseGlobalMCPSystem() instead
func Shutdown() {
	log.Printf("WARNING: Shutdown() is deprecated. Use CloseGlobalMCPSystem() instead.")
	CloseGlobalMCPSystem()
}

// initializeGlobalInstances initializes the global Client and Manager instances
func initializeGlobalInstances() error {
	// Use the existing global logger
	logger := GetGlobalLogger()
	
	// Find and load configuration
	config, err := findAndLoadConfig()
	if err != nil {
		return fmt.Errorf("failed to load configuration: %w", err)
	}
	
	// Create global client and manager instances
	globalClient = NewClient(config, logger)
	globalManager = NewManager(config, logger)
	
	// Auto-connect the client for backward compatibility
	ctx := context.Background()
	if err := globalClient.Connect(ctx); err != nil {
		logger.Warn("Failed to auto-connect global client", Field{Key: "error", Value: err.Error()})
		// Don't return error here to maintain backward compatibility
		// The client can still be used, but connections will be established on-demand
	}
	
	// Auto-start the manager for backward compatibility
	if err := globalManager.Start(ctx); err != nil {
		logger.Warn("Failed to auto-start global manager", Field{Key: "error", Value: err.Error()})
		// Don't return error here to maintain backward compatibility
	}
	
	logger.Info("Initialized global MCP instances")
	return nil
}

// findAndLoadConfig finds and loads the MCP configuration file
func findAndLoadConfig() (*Config, error) {
	// Get executable directory for config search
	ex, err := os.Executable()
	if err != nil {
		return nil, fmt.Errorf("failed to get executable path: %w", err)
	}
	exPath := filepath.Dir(ex)
	
	// Search paths for configuration file
	searchPaths := []string{
		exPath,
		filepath.Join(exPath, ".."),
		".", // Current working directory
	}
	
	loader := NewConfigLoader(GetGlobalLogger())
	
	// Try to load from each search path
	for _, dir := range searchPaths {
		configPath := filepath.Join(dir, ".mcp.json")
		config, err := loader.LoadFromFile(configPath)
		if err == nil {
			// Validate the configuration
			if validateErr := loader.Validate(config); validateErr != nil {
				return nil, fmt.Errorf("invalid configuration in %s: %w", configPath, validateErr)
			}
			
			GetGlobalLogger().Info("Loaded configuration", Field{Key: "path", Value: configPath})
			return config, nil
		}
	}
	
	// If no config file found, try environment variables
	config, err := loader.LoadFromEnv()
	if err == nil && len(config.Servers) > 0 {
		if validateErr := loader.Validate(config); validateErr != nil {
			return nil, fmt.Errorf("invalid environment configuration: %w", validateErr)
		}
		
		GetGlobalLogger().Info("Loaded configuration from environment variables")
		return config, nil
	}
	
	// Return empty config if nothing found (for backward compatibility)
	GetGlobalLogger().Warn("No configuration found, using empty configuration")
	return &Config{
		Servers: make(map[string]ServerConfig),
		Global:  GlobalConfig{},
		Logging: LoggingConfig{Level: "info", Format: "text"},
	}, nil
}

// Legacy support functions for backward compatibility with existing MCPSystem

var (
	legacyMCPSystem *MCPSystem
	legacyOnce      sync.Once
)

// getLegacyMCPSystem returns the legacy MCPSystem instance
func getLegacyMCPSystem() (*MCPSystem, error) {
	var err error
	legacyOnce.Do(func() {
		// Get executable directory
		ex, execErr := os.Executable()
		if execErr != nil {
			err = fmt.Errorf("failed to get executable path: %w", execErr)
			return
		}
		exPath := filepath.Dir(ex)
		
		legacyMCPSystem = NewMCPSystem()
		err = legacyMCPSystem.Load([]string{exPath, filepath.Join(exPath, "..")})
	})
	
	if err != nil {
		return nil, err
	}
	return legacyMCPSystem, nil
}

// closeLegacyMCPSystem closes the legacy MCP system
func closeLegacyMCPSystem() {
	if legacyMCPSystem != nil {
		legacyMCPSystem.Close()
	}
}

// Convenience functions that wrap the global instances

// ConnectAll connects all configured servers using the global client
// Deprecated: Use GetClient() and call Connect() directly
func ConnectAll(ctx context.Context) error {
	log.Printf("WARNING: ConnectAll() is deprecated. Use GetClient() and call Connect() directly.")
	
	client, err := GetClient()
	if err != nil {
		return err
	}
	
	return client.Connect(ctx)
}

// DisconnectAll disconnects all servers using the global client
// Deprecated: Use GetClient() and call Disconnect() directly
func DisconnectAll() error {
	log.Printf("WARNING: DisconnectAll() is deprecated. Use GetClient() and call Disconnect() directly.")
	
	client, err := GetClient()
	if err != nil {
		return err
	}
	
	return client.Disconnect()
}

// ListAllTools lists all tools using the global client
// Deprecated: Use GetClient() and call ListTools() directly
func ListAllTools(ctx context.Context) ([]Tool, error) {
	log.Printf("WARNING: ListAllTools() is deprecated. Use GetClient() and call ListTools() directly.")
	
	client, err := GetClient()
	if err != nil {
		return nil, err
	}
	
	return client.ListTools(ctx)
}

// CallTool calls a tool using the global client
// Deprecated: Use GetClient() and call CallTool() directly
func CallTool(ctx context.Context, name string, args map[string]any) (*ToolResult, error) {
	log.Printf("WARNING: CallTool() is deprecated. Use GetClient() and call CallTool() directly.")
	
	client, err := GetClient()
	if err != nil {
		return nil, err
	}
	
	return client.CallTool(ctx, name, args)
}

// IsConnected checks if any servers are connected using the global client
// Deprecated: Use GetClient() and call IsConnected() directly
func IsConnected() bool {
	client, err := GetClient()
	if err != nil {
		return false
	}
	
	return client.IsConnected()
}

// HealthCheck performs health check using the global client
// Deprecated: Use GetClient() and call Health() directly
func HealthCheck(ctx context.Context) error {
	log.Printf("WARNING: HealthCheck() is deprecated. Use GetClient() and call Health() directly.")
	
	client, err := GetClient()
	if err != nil {
		return err
	}
	
	return client.Health(ctx)
}

// AddServer adds a server using the global manager
// Deprecated: Use GetManager() and call AddServer() directly
func AddServer(name string, config ServerConfig) error {
	log.Printf("WARNING: AddServer() is deprecated. Use GetManager() and call AddServer() directly.")
	
	manager, err := GetManager()
	if err != nil {
		return err
	}
	
	return manager.AddServer(name, config)
}

// RemoveServer removes a server using the global manager
// Deprecated: Use GetManager() and call RemoveServer() directly
func RemoveServer(name string) error {
	log.Printf("WARNING: RemoveServer() is deprecated. Use GetManager() and call RemoveServer() directly.")
	
	manager, err := GetManager()
	if err != nil {
		return err
	}
	
	return manager.RemoveServer(name)
}

// ListServers lists all servers using the global manager
// Deprecated: Use GetManager() and call ListServers() directly
func ListServers() []string {
	manager, err := GetManager()
	if err != nil {
		return []string{}
	}
	
	return manager.ListServers()
}