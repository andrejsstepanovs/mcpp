package mcpp

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
	"time"
)

// LogLevel represents different logging levels
type LogLevel int

const (
	LogLevelDebug LogLevel = iota
	LogLevelInfo
	LogLevelWarn
	LogLevelError
)

// String returns the string representation of the log level
func (l LogLevel) String() string {
	switch l {
	case LogLevelDebug:
		return "DEBUG"
	case LogLevelInfo:
		return "INFO"
	case LogLevelWarn:
		return "WARN"
	case LogLevelError:
		return "ERROR"
	default:
		return "UNKNOWN"
	}
}

// ParseLogLevel parses a string into a LogLevel
func ParseLogLevel(level string) LogLevel {
	switch strings.ToLower(level) {
	case "debug":
		return LogLevelDebug
	case "info":
		return LogLevelInfo
	case "warn", "warning":
		return LogLevelWarn
	case "error":
		return LogLevelError
	default:
		return LogLevelInfo
	}
}

// defaultLogger implements the Logger interface
type defaultLogger struct {
	level  LogLevel
	format string
	writer io.Writer
	fields []Field
}

// NewLogger creates a new logger with the specified configuration.
//
// This function creates a logger instance configured according to the provided
// LoggingConfig. It handles output destination setup (stdout, stderr, or file)
// and configures the log level and format.
//
// Parameters:
//   - config: Logging configuration specifying level, format, and output
//
// Returns a configured Logger instance.
func NewLogger(config LoggingConfig) Logger {
	level := ParseLogLevel(config.Level)
	
	var writer io.Writer
	switch config.Output {
	case "stdout":
		writer = os.Stdout
	case "stderr":
		writer = os.Stderr
	default:
		// Try to open as file, fallback to stderr
		if file, err := os.OpenFile(config.Output, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644); err == nil {
			writer = file
		} else {
			writer = os.Stderr
		}
	}
	
	return &defaultLogger{
		level:  level,
		format: config.Format,
		writer: writer,
		fields: make([]Field, 0),
	}
}

// NewDefaultLogger creates a logger with default settings.
//
// This function creates a logger with sensible defaults: info level, text format,
// and stderr output. This is suitable for most applications that don't need
// custom logging configuration.
//
// Returns a Logger instance with default configuration.
func NewDefaultLogger() Logger {
	return NewLogger(LoggingConfig{
		Level:  "info",
		Format: "text",
		Output: "stderr",
	})
}

// Debug logs a debug-level message
func (l *defaultLogger) Debug(msg string, fields ...Field) {
	l.log(LogLevelDebug, msg, fields...)
}

// Info logs an info-level message
func (l *defaultLogger) Info(msg string, fields ...Field) {
	l.log(LogLevelInfo, msg, fields...)
}

// Warn logs a warning-level message
func (l *defaultLogger) Warn(msg string, fields ...Field) {
	l.log(LogLevelWarn, msg, fields...)
}

// Error logs an error-level message
func (l *defaultLogger) Error(msg string, fields ...Field) {
	l.log(LogLevelError, msg, fields...)
}

// With returns a new logger with additional fields
func (l *defaultLogger) With(fields ...Field) Logger {
	newFields := make([]Field, len(l.fields)+len(fields))
	copy(newFields, l.fields)
	copy(newFields[len(l.fields):], fields)
	
	return &defaultLogger{
		level:  l.level,
		format: l.format,
		writer: l.writer,
		fields: newFields,
	}
}

// log performs the actual logging
func (l *defaultLogger) log(level LogLevel, msg string, fields ...Field) {
	if level < l.level {
		return
	}
	
	allFields := make([]Field, len(l.fields)+len(fields))
	copy(allFields, l.fields)
	copy(allFields[len(l.fields):], fields)
	
	var output string
	if l.format == "json" {
		output = l.formatJSON(level, msg, allFields)
	} else {
		output = l.formatText(level, msg, allFields)
	}
	
	fmt.Fprintln(l.writer, output)
}

// formatText formats the log entry as human-readable text
func (l *defaultLogger) formatText(level LogLevel, msg string, fields []Field) string {
	timestamp := time.Now().Format("2006-01-02 15:04:05")
	
	var parts []string
	parts = append(parts, fmt.Sprintf("[%s]", timestamp))
	parts = append(parts, fmt.Sprintf("[%s]", level.String()))
	parts = append(parts, msg)
	
	if len(fields) > 0 {
		var fieldParts []string
		for _, field := range fields {
			fieldParts = append(fieldParts, fmt.Sprintf("%s=%v", field.Key, field.Value))
		}
		parts = append(parts, fmt.Sprintf("{%s}", strings.Join(fieldParts, ", ")))
	}
	
	return strings.Join(parts, " ")
}

// formatJSON formats the log entry as JSON
func (l *defaultLogger) formatJSON(level LogLevel, msg string, fields []Field) string {
	entry := map[string]interface{}{
		"timestamp": time.Now().Format(time.RFC3339),
		"level":     level.String(),
		"message":   msg,
	}
	
	for _, field := range fields {
		entry[field.Key] = field.Value
	}
	
	data, err := json.Marshal(entry)
	if err != nil {
		// Fallback to simple format if JSON marshaling fails
		return fmt.Sprintf(`{"timestamp":"%s","level":"%s","message":"%s","error":"json_marshal_failed"}`,
			time.Now().Format(time.RFC3339), level.String(), msg)
	}
	
	return string(data)
}

// NoOpLogger is a logger that does nothing (useful for testing)
type NoOpLogger struct{}

// NewNoOpLogger creates a logger that discards all log messages.
//
// This function creates a logger that ignores all log messages, which is useful
// for testing scenarios where log output is not desired or for applications
// that want to completely disable logging.
//
// Returns a Logger instance that discards all messages.
func NewNoOpLogger() Logger {
	return &NoOpLogger{}
}

func (n *NoOpLogger) Debug(msg string, fields ...Field) {}
func (n *NoOpLogger) Info(msg string, fields ...Field)  {}
func (n *NoOpLogger) Warn(msg string, fields ...Field)  {}
func (n *NoOpLogger) Error(msg string, fields ...Field) {}
func (n *NoOpLogger) With(fields ...Field) Logger       { return n }

// Helper functions for creating common log fields

// F creates a new Field for structured logging.
//
// This is a convenience function for creating logging fields with less typing.
// It's equivalent to Field{Key: key, Value: value}.
//
// Parameters:
//   - key: The field name
//   - value: The field value (can be any type)
//
// Returns a Field instance.
func F(key string, value interface{}) Field {
	return Field{Key: key, Value: value}
}

// ServerField creates a server name field
func ServerField(serverName string) Field {
	return F("server", serverName)
}

// ErrorField creates an error field
func ErrorField(err error) Field {
	return F("error", err.Error())
}

// DurationField creates a duration field
func DurationField(duration time.Duration) Field {
	return F("duration", duration.String())
}

// CountField creates a count field
func CountField(count int64) Field {
	return F("count", count)
}

// ProcessIDField creates a process ID field
func ProcessIDField(pid int) Field {
	return F("pid", pid)
}

// ToolField creates a tool name field
func ToolField(toolName string) Field {
	return F("tool", toolName)
}

// StatusField creates a status field
func StatusField(status string) Field {
	return F("status", status)
}

// Global logger instance for backward compatibility
var globalLogger Logger = NewDefaultLogger()

// SetGlobalLogger sets the global logger instance
func SetGlobalLogger(logger Logger) {
	globalLogger = logger
}

// GetGlobalLogger returns the global logger instance
func GetGlobalLogger() Logger {
	return globalLogger
}

// Package-level logging functions for convenience
func LogDebug(msg string, fields ...Field) {
	globalLogger.Debug(msg, fields...)
}

func LogInfo(msg string, fields ...Field) {
	globalLogger.Info(msg, fields...)
}

func LogWarn(msg string, fields ...Field) {
	globalLogger.Warn(msg, fields...)
}

func LogError(msg string, fields ...Field) {
	globalLogger.Error(msg, fields...)
}