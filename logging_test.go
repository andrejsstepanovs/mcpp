package mcpp

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLogLevel(t *testing.T) {
	t.Run("string representation", func(t *testing.T) {
		assert.Equal(t, "DEBUG", LogLevelDebug.String())
		assert.Equal(t, "INFO", LogLevelInfo.String())
		assert.Equal(t, "WARN", LogLevelWarn.String())
		assert.Equal(t, "ERROR", LogLevelError.String())
	})
	
	t.Run("parse log level", func(t *testing.T) {
		assert.Equal(t, LogLevelDebug, ParseLogLevel("debug"))
		assert.Equal(t, LogLevelInfo, ParseLogLevel("info"))
		assert.Equal(t, LogLevelWarn, ParseLogLevel("warn"))
		assert.Equal(t, LogLevelWarn, ParseLogLevel("warning"))
		assert.Equal(t, LogLevelError, ParseLogLevel("error"))
		assert.Equal(t, LogLevelInfo, ParseLogLevel("unknown"))
	})
}

func TestDefaultLogger(t *testing.T) {
	t.Run("text format logging", func(t *testing.T) {
		var buf bytes.Buffer
		logger := &defaultLogger{
			level:  LogLevelDebug,
			format: "text",
			writer: &buf,
			fields: []Field{},
		}
		
		logger.Info("test message", F("key", "value"))
		
		output := buf.String()
		assert.Contains(t, output, "[INFO]")
		assert.Contains(t, output, "test message")
		assert.Contains(t, output, "key=value")
	})
	
	t.Run("json format logging", func(t *testing.T) {
		var buf bytes.Buffer
		logger := &defaultLogger{
			level:  LogLevelDebug,
			format: "json",
			writer: &buf,
			fields: []Field{},
		}
		
		logger.Info("test message", F("key", "value"))
		
		output := strings.TrimSpace(buf.String())
		
		var logEntry map[string]interface{}
		err := json.Unmarshal([]byte(output), &logEntry)
		require.NoError(t, err)
		
		assert.Equal(t, "INFO", logEntry["level"])
		assert.Equal(t, "test message", logEntry["message"])
		assert.Equal(t, "value", logEntry["key"])
		assert.Contains(t, logEntry, "timestamp")
	})
	
	t.Run("log level filtering", func(t *testing.T) {
		var buf bytes.Buffer
		logger := &defaultLogger{
			level:  LogLevelWarn,
			format: "text",
			writer: &buf,
			fields: []Field{},
		}
		
		logger.Debug("debug message")
		logger.Info("info message")
		logger.Warn("warn message")
		logger.Error("error message")
		
		output := buf.String()
		assert.NotContains(t, output, "debug message")
		assert.NotContains(t, output, "info message")
		assert.Contains(t, output, "warn message")
		assert.Contains(t, output, "error message")
	})
	
	t.Run("with fields", func(t *testing.T) {
		var buf bytes.Buffer
		logger := &defaultLogger{
			level:  LogLevelDebug,
			format: "text",
			writer: &buf,
			fields: []Field{F("component", "test")},
		}
		
		newLogger := logger.With(F("server", "test-server"))
		newLogger.Info("test message")
		
		output := buf.String()
		assert.Contains(t, output, "component=test")
		assert.Contains(t, output, "server=test-server")
	})
}

func TestNewLogger(t *testing.T) {
	t.Run("create with config", func(t *testing.T) {
		config := LoggingConfig{
			Level:  "debug",
			Format: "json",
			Output: "stdout",
		}
		
		logger := NewLogger(config)
		assert.NotNil(t, logger)
		
		// Test that it's actually a defaultLogger
		defaultLogger, ok := logger.(*defaultLogger)
		require.True(t, ok)
		assert.Equal(t, LogLevelDebug, defaultLogger.level)
		assert.Equal(t, "json", defaultLogger.format)
	})
}

func TestNoOpLogger(t *testing.T) {
	logger := NewNoOpLogger()
	
	// These should not panic or cause any side effects
	logger.Debug("debug message")
	logger.Info("info message")
	logger.Warn("warn message")
	logger.Error("error message")
	
	newLogger := logger.With(F("key", "value"))
	assert.Equal(t, logger, newLogger)
}

func TestLoggerHelperFunctions(t *testing.T) {
	t.Run("field creation", func(t *testing.T) {
		field := F("key", "value")
		assert.Equal(t, "key", field.Key)
		assert.Equal(t, "value", field.Value)
	})
	
	t.Run("server field", func(t *testing.T) {
		field := ServerField("test-server")
		assert.Equal(t, "server", field.Key)
		assert.Equal(t, "test-server", field.Value)
	})
	
	t.Run("error field", func(t *testing.T) {
		err := NewConnectionError("test", "test error", nil)
		field := ErrorField(err)
		assert.Equal(t, "error", field.Key)
		assert.Contains(t, field.Value.(string), "test error")
	})
	
	t.Run("duration field", func(t *testing.T) {
		field := DurationField(1000000) // 1ms in nanoseconds
		assert.Equal(t, "duration", field.Key)
		assert.Contains(t, field.Value.(string), "1")
	})
	
	t.Run("count field", func(t *testing.T) {
		field := CountField(42)
		assert.Equal(t, "count", field.Key)
		assert.Equal(t, int64(42), field.Value)
	})
	
	t.Run("process id field", func(t *testing.T) {
		field := ProcessIDField(1234)
		assert.Equal(t, "pid", field.Key)
		assert.Equal(t, 1234, field.Value)
	})
	
	t.Run("tool field", func(t *testing.T) {
		field := ToolField("test-tool")
		assert.Equal(t, "tool", field.Key)
		assert.Equal(t, "test-tool", field.Value)
	})
	
	t.Run("status field", func(t *testing.T) {
		field := StatusField("connected")
		assert.Equal(t, "status", field.Key)
		assert.Equal(t, "connected", field.Value)
	})
}

func TestGlobalLogger(t *testing.T) {
	// Save original logger
	originalLogger := GetGlobalLogger()
	defer SetGlobalLogger(originalLogger)
	
	t.Run("set and get global logger", func(t *testing.T) {
		testLogger := NewNoOpLogger()
		SetGlobalLogger(testLogger)
		
		retrievedLogger := GetGlobalLogger()
		assert.Equal(t, testLogger, retrievedLogger)
	})
	
	t.Run("package level logging functions", func(t *testing.T) {
		var buf bytes.Buffer
		testLogger := &defaultLogger{
			level:  LogLevelDebug,
			format: "text",
			writer: &buf,
			fields: []Field{},
		}
		SetGlobalLogger(testLogger)
		
		LogInfo("test message", F("key", "value"))
		
		output := buf.String()
		assert.Contains(t, output, "test message")
		assert.Contains(t, output, "key=value")
	})
}

func TestLevelFilter(t *testing.T) {
	filter := &LevelFilter{MinLevel: LogLevelWarn}
	
	t.Run("should log at or above level", func(t *testing.T) {
		assert.False(t, filter.ShouldLog(LogLevelDebug, "debug", nil))
		assert.False(t, filter.ShouldLog(LogLevelInfo, "info", nil))
		assert.True(t, filter.ShouldLog(LogLevelWarn, "warn", nil))
		assert.True(t, filter.ShouldLog(LogLevelError, "error", nil))
	})
}

func TestComponentFilter(t *testing.T) {
	t.Run("empty allowed components allows all", func(t *testing.T) {
		filter := &ComponentFilter{AllowedComponents: map[string]bool{}}
		
		fields := []Field{F("component", "test")}
		assert.True(t, filter.ShouldLog(LogLevelInfo, "message", fields))
	})
	
	t.Run("filters by allowed components", func(t *testing.T) {
		filter := &ComponentFilter{
			AllowedComponents: map[string]bool{
				"client": true,
				"server": true,
			},
		}
		
		clientFields := []Field{F("component", "client")}
		serverFields := []Field{F("component", "server")}
		protocolFields := []Field{F("component", "protocol")}
		noComponentFields := []Field{F("other", "value")}
		
		assert.True(t, filter.ShouldLog(LogLevelInfo, "message", clientFields))
		assert.True(t, filter.ShouldLog(LogLevelInfo, "message", serverFields))
		assert.False(t, filter.ShouldLog(LogLevelInfo, "message", protocolFields))
		assert.True(t, filter.ShouldLog(LogLevelInfo, "message", noComponentFields))
	})
}

func TestEnhancedLogger(t *testing.T) {
	t.Run("logging with filters", func(t *testing.T) {
		var buf bytes.Buffer
		config := LoggingConfig{
			Level:  "debug",
			Format: "text",
			Output: "stderr", // Will be overridden by our buffer
		}
		
		levelFilter := &LevelFilter{MinLevel: LogLevelWarn}
		logger := NewEnhancedLogger(config, levelFilter).(*enhancedLogger)
		logger.defaultLogger.writer = &buf
		
		logger.Debug("debug message")
		logger.Info("info message")
		logger.Warn("warn message")
		logger.Error("error message")
		
		output := buf.String()
		assert.NotContains(t, output, "debug message")
		assert.NotContains(t, output, "info message")
		assert.Contains(t, output, "warn message")
		assert.Contains(t, output, "error message")
	})
	
	t.Run("component filtering", func(t *testing.T) {
		var buf bytes.Buffer
		config := LoggingConfig{
			Level:  "debug",
			Format: "text",
			Output: "stderr",
		}
		
		componentFilter := &ComponentFilter{
			AllowedComponents: map[string]bool{"client": true},
		}
		logger := NewEnhancedLogger(config, componentFilter).(*enhancedLogger)
		logger.defaultLogger.writer = &buf
		
		logger.Info("client message", F("component", "client"))
		logger.Info("server message", F("component", "server"))
		
		output := buf.String()
		assert.Contains(t, output, "client message")
		assert.NotContains(t, output, "server message")
	})
}

func TestLoggerBuilder(t *testing.T) {
	t.Run("build basic logger", func(t *testing.T) {
		logger := NewLoggerBuilder().
			WithLevel("debug").
			WithFormat("json").
			WithOutput("stdout").
			Build()
		
		assert.NotNil(t, logger)
	})
	
	t.Run("build with filters", func(t *testing.T) {
		logger := NewLoggerBuilder().
			WithLevel("info").
			WithMinLevel(LogLevelWarn).
			WithComponents("client", "server").
			Build()
		
		assert.NotNil(t, logger)
		
		// Should be an enhanced logger
		_, ok := logger.(*enhancedLogger)
		assert.True(t, ok)
	})
}

func TestComponentLoggers(t *testing.T) {
	config := LoggingConfig{
		Level:  "debug",
		Format: "text",
		Output: "stderr",
	}
	
	t.Run("client logger", func(t *testing.T) {
		logger := NewClientLogger(config)
		assert.NotNil(t, logger)
	})
	
	t.Run("manager logger", func(t *testing.T) {
		logger := NewManagerLogger(config)
		assert.NotNil(t, logger)
	})
	
	t.Run("session logger", func(t *testing.T) {
		logger := NewSessionLogger(config, "test-server")
		assert.NotNil(t, logger)
	})
	
	t.Run("protocol logger", func(t *testing.T) {
		logger := NewProtocolLogger(config)
		assert.NotNil(t, logger)
	})
	
	t.Run("transport logger", func(t *testing.T) {
		logger := NewTransportLogger(config, "test-server")
		assert.NotNil(t, logger)
	})
	
	t.Run("config logger", func(t *testing.T) {
		logger := NewConfigLogger(config)
		assert.NotNil(t, logger)
	})
	
	t.Run("tool logger", func(t *testing.T) {
		logger := NewToolLogger(config, "test-server", "test-tool")
		assert.NotNil(t, logger)
	})
}