package mcpp

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

// LogFilter allows filtering log messages based on content or fields
type LogFilter interface {
	ShouldLog(level LogLevel, msg string, fields []Field) bool
}

// LevelFilter filters messages based on minimum log level
type LevelFilter struct {
	MinLevel LogLevel
}

// ShouldLog returns true if the message level is at or above the minimum level
func (f *LevelFilter) ShouldLog(level LogLevel, msg string, fields []Field) bool {
	return level >= f.MinLevel
}

// ComponentFilter filters messages based on component field
type ComponentFilter struct {
	AllowedComponents map[string]bool
}

// ShouldLog returns true if the component is in the allowed list
func (f *ComponentFilter) ShouldLog(level LogLevel, msg string, fields []Field) bool {
	if len(f.AllowedComponents) == 0 {
		return true // No filter means allow all
	}
	
	for _, field := range fields {
		if field.Key == "component" {
			if component, ok := field.Value.(string); ok {
				return f.AllowedComponents[component]
			}
		}
	}
	
	return true // No component field means allow
}

// enhancedLogger extends the basic logger with filtering and rotation
type enhancedLogger struct {
	*defaultLogger
	filters []LogFilter
	mutex   sync.RWMutex
}

// NewEnhancedLogger creates a logger with advanced features
func NewEnhancedLogger(config LoggingConfig, filters ...LogFilter) Logger {
	baseLogger := NewLogger(config).(*defaultLogger)
	
	return &enhancedLogger{
		defaultLogger: baseLogger,
		filters:       filters,
	}
}

// Debug logs a debug-level message with filtering
func (l *enhancedLogger) Debug(msg string, fields ...Field) {
	l.logWithFilters(LogLevelDebug, msg, fields...)
}

// Info logs an info-level message with filtering
func (l *enhancedLogger) Info(msg string, fields ...Field) {
	l.logWithFilters(LogLevelInfo, msg, fields...)
}

// Warn logs a warning-level message with filtering
func (l *enhancedLogger) Warn(msg string, fields ...Field) {
	l.logWithFilters(LogLevelWarn, msg, fields...)
}

// Error logs an error-level message with filtering
func (l *enhancedLogger) Error(msg string, fields ...Field) {
	l.logWithFilters(LogLevelError, msg, fields...)
}

// With returns a new logger with additional fields
func (l *enhancedLogger) With(fields ...Field) Logger {
	baseLogger := l.defaultLogger.With(fields...).(*defaultLogger)
	
	return &enhancedLogger{
		defaultLogger: baseLogger,
		filters:       l.filters,
	}
}

// logWithFilters applies all filters before logging
func (l *enhancedLogger) logWithFilters(level LogLevel, msg string, fields ...Field) {
	l.mutex.RLock()
	defer l.mutex.RUnlock()
	
	// Apply all filters
	for _, filter := range l.filters {
		if !filter.ShouldLog(level, msg, fields) {
			return // Filtered out
		}
	}
	
	// Use the base logger's log method
	l.defaultLogger.log(level, msg, fields...)
}

// AddFilter adds a new filter to the logger
func (l *enhancedLogger) AddFilter(filter LogFilter) {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	l.filters = append(l.filters, filter)
}

// RemoveFilters removes all filters
func (l *enhancedLogger) RemoveFilters() {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	l.filters = l.filters[:0]
}

// FileRotatingLogger provides log rotation capabilities
type FileRotatingLogger struct {
	Logger
	filePath    string
	maxSize     int64
	maxFiles    int
	currentSize int64
	mutex       sync.Mutex
}

// NewFileRotatingLogger creates a logger that rotates files based on size
func NewFileRotatingLogger(config LoggingConfig, maxSize int64, maxFiles int) (Logger, error) {
	if config.Output == "stdout" || config.Output == "stderr" {
		return nil, fmt.Errorf("file rotation not supported for stdout/stderr")
	}
	
	// Ensure directory exists
	dir := filepath.Dir(config.Output)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create log directory: %w", err)
	}
	
	// Get current file size
	var currentSize int64
	if stat, err := os.Stat(config.Output); err == nil {
		currentSize = stat.Size()
	}
	
	baseLogger := NewLogger(config)
	
	return &FileRotatingLogger{
		Logger:      baseLogger,
		filePath:    config.Output,
		maxSize:     maxSize,
		maxFiles:    maxFiles,
		currentSize: currentSize,
	}, nil
}

// rotateIfNeeded rotates the log file if it exceeds the maximum size
func (l *FileRotatingLogger) rotateIfNeeded() error {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	
	if l.currentSize < l.maxSize {
		return nil
	}
	
	// Rotate existing files
	for i := l.maxFiles - 1; i > 0; i-- {
		oldPath := fmt.Sprintf("%s.%d", l.filePath, i)
		newPath := fmt.Sprintf("%s.%d", l.filePath, i+1)
		
		if i == l.maxFiles-1 {
			// Remove the oldest file
			os.Remove(newPath)
		}
		
		if _, err := os.Stat(oldPath); err == nil {
			os.Rename(oldPath, newPath)
		}
	}
	
	// Move current file to .1
	if _, err := os.Stat(l.filePath); err == nil {
		os.Rename(l.filePath, l.filePath+".1")
	}
	
	l.currentSize = 0
	return nil
}

// Write intercepts writes to track file size
func (l *FileRotatingLogger) Write(p []byte) (n int, err error) {
	if err := l.rotateIfNeeded(); err != nil {
		return 0, err
	}
	
	// This is a simplified approach - in a real implementation,
	// we'd need to intercept the actual file writes
	l.currentSize += int64(len(p))
	
	return len(p), nil
}

// LoggerFactory creates loggers based on configuration
type LoggerFactory struct {
	defaultConfig LoggingConfig
}

// NewLoggerFactory creates a new logger factory
func NewLoggerFactory(defaultConfig LoggingConfig) *LoggerFactory {
	return &LoggerFactory{
		defaultConfig: defaultConfig,
	}
}

// CreateLogger creates a logger with the specified configuration
func (f *LoggerFactory) CreateLogger(config *LoggingConfig) Logger {
	if config == nil {
		config = &f.defaultConfig
	}
	
	return NewLogger(*config)
}

// CreateEnhancedLogger creates an enhanced logger with filters
func (f *LoggerFactory) CreateEnhancedLogger(config *LoggingConfig, filters ...LogFilter) Logger {
	if config == nil {
		config = &f.defaultConfig
	}
	
	return NewEnhancedLogger(*config, filters...)
}

// CreateRotatingLogger creates a rotating file logger
func (f *LoggerFactory) CreateRotatingLogger(config *LoggingConfig, maxSize int64, maxFiles int) (Logger, error) {
	if config == nil {
		config = &f.defaultConfig
	}
	
	return NewFileRotatingLogger(*config, maxSize, maxFiles)
}

// LoggerBuilder provides a fluent interface for creating loggers
type LoggerBuilder struct {
	config  LoggingConfig
	filters []LogFilter
}

// NewLoggerBuilder creates a new logger builder
func NewLoggerBuilder() *LoggerBuilder {
	return &LoggerBuilder{
		config: LoggingConfig{
			Level:  "info",
			Format: "text",
			Output: "stderr",
		},
		filters: make([]LogFilter, 0),
	}
}

// WithLevel sets the log level
func (b *LoggerBuilder) WithLevel(level string) *LoggerBuilder {
	b.config.Level = level
	return b
}

// WithFormat sets the log format
func (b *LoggerBuilder) WithFormat(format string) *LoggerBuilder {
	b.config.Format = format
	return b
}

// WithOutput sets the log output
func (b *LoggerBuilder) WithOutput(output string) *LoggerBuilder {
	b.config.Output = output
	return b
}

// WithFilter adds a filter
func (b *LoggerBuilder) WithFilter(filter LogFilter) *LoggerBuilder {
	b.filters = append(b.filters, filter)
	return b
}

// WithMinLevel adds a minimum level filter
func (b *LoggerBuilder) WithMinLevel(level LogLevel) *LoggerBuilder {
	return b.WithFilter(&LevelFilter{MinLevel: level})
}

// WithComponents adds a component filter
func (b *LoggerBuilder) WithComponents(components ...string) *LoggerBuilder {
	allowed := make(map[string]bool)
	for _, component := range components {
		allowed[component] = true
	}
	return b.WithFilter(&ComponentFilter{AllowedComponents: allowed})
}

// Build creates the logger
func (b *LoggerBuilder) Build() Logger {
	if len(b.filters) > 0 {
		return NewEnhancedLogger(b.config, b.filters...)
	}
	return NewLogger(b.config)
}

// BuildRotating creates a rotating file logger
func (b *LoggerBuilder) BuildRotating(maxSize int64, maxFiles int) (Logger, error) {
	logger, err := NewFileRotatingLogger(b.config, maxSize, maxFiles)
	if err != nil {
		return nil, err
	}
	
	if len(b.filters) > 0 {
		// Wrap with enhanced logger for filtering
		enhanced := &enhancedLogger{
			defaultLogger: logger.(*defaultLogger),
			filters:       b.filters,
		}
		return enhanced, nil
	}
	
	return logger, nil
}

// Predefined component names for consistent logging
const (
	ComponentClient    = "client"
	ComponentManager   = "manager"
	ComponentSession   = "session"
	ComponentProtocol  = "protocol"
	ComponentTransport = "transport"
	ComponentConfig    = "config"
	ComponentTool      = "tool"
)

// Helper functions for creating component-specific loggers
func NewClientLogger(config LoggingConfig) Logger {
	return NewEnhancedLogger(config).With(F("component", ComponentClient))
}

func NewManagerLogger(config LoggingConfig) Logger {
	return NewEnhancedLogger(config).With(F("component", ComponentManager))
}

func NewSessionLogger(config LoggingConfig, serverName string) Logger {
	return NewEnhancedLogger(config).With(
		F("component", ComponentSession),
		F("server", serverName),
	)
}

func NewProtocolLogger(config LoggingConfig) Logger {
	return NewEnhancedLogger(config).With(F("component", ComponentProtocol))
}

func NewTransportLogger(config LoggingConfig, serverName string) Logger {
	return NewEnhancedLogger(config).With(
		F("component", ComponentTransport),
		F("server", serverName),
	)
}

func NewConfigLogger(config LoggingConfig) Logger {
	return NewEnhancedLogger(config).With(F("component", ComponentConfig))
}

func NewToolLogger(config LoggingConfig, serverName, toolName string) Logger {
	return NewEnhancedLogger(config).With(
		F("component", ComponentTool),
		F("server", serverName),
		F("tool", toolName),
	)
}