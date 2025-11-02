package mcpp

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRetryWithPolicy(t *testing.T) {
	t.Run("successful operation on first try", func(t *testing.T) {
		ctx := context.Background()
		policy := &RetryPolicy{
			MaxAttempts:   3,
			InitialDelay:  10 * time.Millisecond,
			MaxDelay:      100 * time.Millisecond,
			BackoffFactor: 2.0,
			RetryableErrors: []ErrorType{ErrorTypeConnection},
		}
		
		callCount := 0
		operation := func() error {
			callCount++
			return nil
		}
		
		err := RetryWithPolicy(ctx, policy, operation)
		assert.NoError(t, err)
		assert.Equal(t, 1, callCount)
	})
	
	t.Run("successful operation after retries", func(t *testing.T) {
		ctx := context.Background()
		policy := &RetryPolicy{
			MaxAttempts:   3,
			InitialDelay:  1 * time.Millisecond,
			MaxDelay:      10 * time.Millisecond,
			BackoffFactor: 2.0,
			RetryableErrors: []ErrorType{ErrorTypeConnection},
		}
		
		callCount := 0
		operation := func() error {
			callCount++
			if callCount < 3 {
				return NewConnectionError("conn_failed", "connection failed", nil)
			}
			return nil
		}
		
		err := RetryWithPolicy(ctx, policy, operation)
		assert.NoError(t, err)
		assert.Equal(t, 3, callCount)
	})
	
	t.Run("non-retryable error fails immediately", func(t *testing.T) {
		ctx := context.Background()
		policy := &RetryPolicy{
			MaxAttempts:   3,
			InitialDelay:  10 * time.Millisecond,
			MaxDelay:      100 * time.Millisecond,
			BackoffFactor: 2.0,
			RetryableErrors: []ErrorType{ErrorTypeConnection},
		}
		
		callCount := 0
		operation := func() error {
			callCount++
			return NewProtocolError("invalid_response", "invalid response", nil)
		}
		
		err := RetryWithPolicy(ctx, policy, operation)
		assert.Error(t, err)
		assert.Equal(t, 1, callCount)
		assert.True(t, IsErrorType(err, ErrorTypeProtocol))
	})
	
	t.Run("max retries exceeded", func(t *testing.T) {
		ctx := context.Background()
		policy := &RetryPolicy{
			MaxAttempts:   2,
			InitialDelay:  1 * time.Millisecond,
			MaxDelay:      10 * time.Millisecond,
			BackoffFactor: 2.0,
			RetryableErrors: []ErrorType{ErrorTypeConnection},
		}
		
		callCount := 0
		operation := func() error {
			callCount++
			return NewConnectionError("conn_failed", "connection failed", nil)
		}
		
		err := RetryWithPolicy(ctx, policy, operation)
		assert.Error(t, err)
		assert.Equal(t, 2, callCount)
		assert.True(t, IsErrorType(err, ErrorTypeConnection))
		assert.Contains(t, err.Error(), "max_retries_exceeded")
	})
	
	t.Run("context cancellation", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		policy := &RetryPolicy{
			MaxAttempts:   3,
			InitialDelay:  100 * time.Millisecond,
			MaxDelay:      1 * time.Second,
			BackoffFactor: 2.0,
			RetryableErrors: []ErrorType{ErrorTypeConnection},
		}
		
		callCount := 0
		operation := func() error {
			callCount++
			if callCount == 1 {
				// Cancel context after first call
				go func() {
					time.Sleep(10 * time.Millisecond)
					cancel()
				}()
				return NewConnectionError("conn_failed", "connection failed", nil)
			}
			return nil
		}
		
		err := RetryWithPolicy(ctx, policy, operation)
		assert.Error(t, err)
		assert.True(t, IsErrorType(err, ErrorTypeTimeout))
		assert.Contains(t, err.Error(), "context_cancelled")
	})
	
	t.Run("nil policy uses default", func(t *testing.T) {
		ctx := context.Background()
		
		callCount := 0
		operation := func() error {
			callCount++
			return nil
		}
		
		err := RetryWithPolicy(ctx, nil, operation)
		assert.NoError(t, err)
		assert.Equal(t, 1, callCount)
	})
}

func TestIsRetryableError(t *testing.T) {
	retryableTypes := []ErrorType{ErrorTypeConnection, ErrorTypeTimeout}
	
	t.Run("retryable MCP error", func(t *testing.T) {
		err := NewConnectionError("conn_failed", "connection failed", nil)
		assert.True(t, isRetryableError(err, retryableTypes))
	})
	
	t.Run("non-retryable MCP error", func(t *testing.T) {
		err := NewProtocolError("invalid_response", "invalid response", nil)
		assert.False(t, isRetryableError(err, retryableTypes))
	})
	
	t.Run("regular error is not retryable", func(t *testing.T) {
		err := errors.New("regular error")
		assert.False(t, isRetryableError(err, retryableTypes))
	})
}

func TestErrorHandler(t *testing.T) {
	t.Run("handle MCP error", func(t *testing.T) {
		logger := NewNoOpLogger()
		handler := NewErrorHandler(logger)
		
		err := NewConnectionError("conn_failed", "connection failed", nil)
		handledErr := handler.Handle(err, "test context", F("server", "test-server"))
		
		assert.Equal(t, err, handledErr)
	})
	
	t.Run("handle nil error", func(t *testing.T) {
		logger := NewNoOpLogger()
		handler := NewErrorHandler(logger)
		
		handledErr := handler.Handle(nil, "test context")
		assert.Nil(t, handledErr)
	})
	
	t.Run("handle regular error", func(t *testing.T) {
		logger := NewNoOpLogger()
		handler := NewErrorHandler(logger)
		
		err := errors.New("regular error")
		handledErr := handler.Handle(err, "test context")
		
		assert.Equal(t, err, handledErr)
	})
	
	t.Run("handle with recovery - successful recovery", func(t *testing.T) {
		logger := NewNoOpLogger()
		handler := NewErrorHandler(logger)
		
		err := NewConnectionError("conn_failed", "connection failed", nil)
		recoveryFn := func() error { return nil }
		
		handledErr := handler.HandleWithRecovery(err, "test context", recoveryFn)
		assert.Nil(t, handledErr)
	})
	
	t.Run("handle with recovery - failed recovery", func(t *testing.T) {
		logger := NewNoOpLogger()
		handler := NewErrorHandler(logger)
		
		err := NewConnectionError("conn_failed", "connection failed", nil)
		recoveryErr := errors.New("recovery failed")
		recoveryFn := func() error { return recoveryErr }
		
		handledErr := handler.HandleWithRecovery(err, "test context", recoveryFn)
		assert.Equal(t, recoveryErr, handledErr)
	})
	
	t.Run("handle with recovery - non-retryable error", func(t *testing.T) {
		logger := NewNoOpLogger()
		handler := NewErrorHandler(logger)
		
		err := NewProtocolError("invalid_response", "invalid response", nil)
		recoveryFn := func() error { return nil }
		
		handledErr := handler.HandleWithRecovery(err, "test context", recoveryFn)
		assert.Equal(t, err, handledErr)
	})
}

func TestErrorHandlerWrapWithContext(t *testing.T) {
	logger := NewNoOpLogger()
	handler := NewErrorHandler(logger)
	
	t.Run("wrap regular error", func(t *testing.T) {
		originalErr := errors.New("original error")
		context := map[string]any{"server": "test-server"}
		
		wrappedErr := handler.WrapWithContext(originalErr, ErrorTypeConnection, 
			"wrapped", "wrapped error", context)
		
		assert.True(t, IsErrorType(wrappedErr, ErrorTypeConnection))
		assert.Equal(t, "wrapped", GetErrorCode(wrappedErr))
		assert.Equal(t, "test-server", GetErrorContext(wrappedErr)["server"])
	})
	
	t.Run("wrap nil error", func(t *testing.T) {
		wrappedErr := handler.WrapWithContext(nil, ErrorTypeConnection, 
			"wrapped", "wrapped error", nil)
		assert.Nil(t, wrappedErr)
	})
}

func TestErrorHandlerPanicRecovery(t *testing.T) {
	logger := NewNoOpLogger()
	handler := NewErrorHandler(logger)
	
	t.Run("recover from panic", func(t *testing.T) {
		var recoveredErr error
		
		func() {
			defer func() {
				recoveredErr = handler.RecoverFromPanic("test context")
			}()
			panic("test panic")
		}()
		
		require.NotNil(t, recoveredErr)
		assert.True(t, IsErrorType(recoveredErr, ErrorTypeSession))
		assert.Contains(t, recoveredErr.Error(), "test panic")
	})
	
	t.Run("no panic to recover", func(t *testing.T) {
		err := handler.RecoverFromPanic("test context")
		assert.Nil(t, err)
	})
	
	t.Run("safe execute with panic", func(t *testing.T) {
		fn := func() error {
			panic("test panic")
		}
		
		err := handler.SafeExecute("test context", fn)
		require.NotNil(t, err)
		assert.True(t, IsErrorType(err, ErrorTypeSession))
		assert.Contains(t, err.Error(), "test panic")
	})
	
	t.Run("safe execute without panic", func(t *testing.T) {
		expectedErr := errors.New("function error")
		fn := func() error {
			return expectedErr
		}
		
		err := handler.SafeExecute("test context", fn)
		assert.Equal(t, expectedErr, err)
	})
	
	t.Run("safe execute success", func(t *testing.T) {
		fn := func() error {
			return nil
		}
		
		err := handler.SafeExecute("test context", fn)
		assert.Nil(t, err)
	})
}

func TestErrorHandlerValidation(t *testing.T) {
	logger := NewNoOpLogger()
	handler := NewErrorHandler(logger)
	
	t.Run("validation success", func(t *testing.T) {
		validator := func() error { return nil }
		
		err := handler.ValidateAndHandle(validator, "test context")
		assert.Nil(t, err)
	})
	
	t.Run("validation failure", func(t *testing.T) {
		validationErr := errors.New("validation failed")
		validator := func() error { return validationErr }
		
		err := handler.ValidateAndHandle(validator, "test context")
		require.NotNil(t, err)
		assert.True(t, IsErrorType(err, ErrorTypeValidation))
	})
}

func TestGlobalErrorHandler(t *testing.T) {
	// Save original handler
	originalHandler := globalErrorHandler
	defer func() { globalErrorHandler = originalHandler }()
	
	t.Run("set and get global error handler", func(t *testing.T) {
		logger := NewNoOpLogger()
		testHandler := NewErrorHandler(logger)
		SetGlobalErrorHandler(testHandler)
		
		retrievedHandler := GetGlobalErrorHandler()
		assert.Equal(t, testHandler, retrievedHandler)
	})
	
	t.Run("get creates handler if nil", func(t *testing.T) {
		globalErrorHandler = nil
		
		handler := GetGlobalErrorHandler()
		assert.NotNil(t, handler)
		assert.Equal(t, handler, globalErrorHandler)
	})
	
	t.Run("package level functions", func(t *testing.T) {
		logger := NewNoOpLogger()
		testHandler := NewErrorHandler(logger)
		SetGlobalErrorHandler(testHandler)
		
		err := errors.New("test error")
		handledErr := HandleError(err, "test context")
		assert.Equal(t, err, handledErr)
		
		recoveryErr := HandleErrorWithRecovery(err, "test context", func() error { return nil })
		assert.Equal(t, err, recoveryErr) // Non-retryable
		
		safeErr := SafeExecute("test context", func() error { return err })
		assert.Equal(t, err, safeErr)
	})
}