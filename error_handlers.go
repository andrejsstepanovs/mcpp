package mcpp

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// RetryableOperation represents an operation that can be retried
type RetryableOperation func() error

// RetryWithPolicy executes an operation with retry logic based on the provided policy
func RetryWithPolicy(ctx context.Context, policy *RetryPolicy, operation RetryableOperation) error {
	if policy == nil {
		policy = DefaultRetryPolicy()
	}
	
	var lastErr error
	delay := policy.InitialDelay
	
	for attempt := 1; attempt <= policy.MaxAttempts; attempt++ {
		// Check context cancellation
		select {
		case <-ctx.Done():
			return NewTimeoutError("context_cancelled", "operation cancelled by context", ctx.Err())
		default:
		}
		
		err := operation()
		if err == nil {
			return nil // Success
		}
		
		lastErr = err
		
		// Check if error is retryable
		if !isRetryableError(err, policy.RetryableErrors) {
			return err // Not retryable, return immediately
		}
		
		// Don't sleep after the last attempt
		if attempt == policy.MaxAttempts {
			break
		}
		
		// Wait before retry
		select {
		case <-ctx.Done():
			return NewTimeoutError("context_cancelled", "operation cancelled during retry delay", ctx.Err())
		case <-time.After(delay):
		}
		
		// Calculate next delay with exponential backoff
		delay = time.Duration(float64(delay) * policy.BackoffFactor)
		if delay > policy.MaxDelay {
			delay = policy.MaxDelay
		}
	}
	
	// All attempts failed
	return NewConnectionError("max_retries_exceeded", 
		fmt.Sprintf("operation failed after %d attempts", policy.MaxAttempts), lastErr)
}

// isRetryableError checks if an error should be retried based on the policy
func isRetryableError(err error, retryableTypes []ErrorType) bool {
	var mcpErr *MCPError
	if !errors.As(err, &mcpErr) {
		// Non-MCP errors are generally not retryable
		return false
	}
	
	for _, retryableType := range retryableTypes {
		if mcpErr.Type == retryableType {
			return true
		}
	}
	
	return false
}

// ErrorHandler provides centralized error handling and logging
type ErrorHandler struct {
	logger Logger
}

// NewErrorHandler creates a new error handler
func NewErrorHandler(logger Logger) *ErrorHandler {
	if logger == nil {
		logger = NewDefaultLogger()
	}
	return &ErrorHandler{logger: logger}
}

// Handle processes an error with appropriate logging and context
func (eh *ErrorHandler) Handle(err error, context string, fields ...Field) error {
	if err == nil {
		return nil
	}
	
	allFields := append([]Field{F("context", context)}, fields...)
	
	var mcpErr *MCPError
	if errors.As(err, &mcpErr) {
		// Add error context to log fields
		for k, v := range mcpErr.Context {
			allFields = append(allFields, F(k, v))
		}
		
		// Log based on error type
		switch mcpErr.Type {
		case ErrorTypeConnection, ErrorTypeTimeout:
			eh.logger.Warn("Recoverable error occurred", append(allFields, ErrorField(err))...)
		case ErrorTypeConfiguration, ErrorTypeValidation:
			eh.logger.Error("Configuration error", append(allFields, ErrorField(err))...)
		case ErrorTypeProtocol:
			eh.logger.Error("Protocol error", append(allFields, ErrorField(err))...)
		default:
			eh.logger.Error("Unknown error occurred", append(allFields, ErrorField(err))...)
		}
	} else {
		// Non-MCP error
		eh.logger.Error("Unhandled error occurred", append(allFields, ErrorField(err))...)
	}
	
	return err
}

// HandleWithRecovery handles an error and attempts recovery if possible
func (eh *ErrorHandler) HandleWithRecovery(err error, context string, recoveryFn func() error, fields ...Field) error {
	if err == nil {
		return nil
	}
	
	// Log the original error
	eh.Handle(err, context, fields...)
	
	// Attempt recovery for retryable errors
	var mcpErr *MCPError
	if errors.As(err, &mcpErr) && mcpErr.Type.IsRetryable() && recoveryFn != nil {
		eh.logger.Info("Attempting error recovery", F("context", context))
		
		if recoveryErr := recoveryFn(); recoveryErr != nil {
			eh.logger.Error("Recovery failed", F("context", context), ErrorField(recoveryErr))
			return recoveryErr
		}
		
		eh.logger.Info("Recovery successful", F("context", context))
		return nil
	}
	
	return err
}

// WrapWithContext wraps an error with additional context information
func (eh *ErrorHandler) WrapWithContext(err error, errorType ErrorType, code, message string, context map[string]any) error {
	if err == nil {
		return nil
	}
	
	wrappedErr := WrapError(err, errorType, code, message)
	
	// Add context information
	if context != nil {
		for k, v := range context {
			wrappedErr = wrappedErr.WithContext(k, v)
		}
	}
	
	return wrappedErr
}

// RecoverFromPanic recovers from panics and converts them to errors
func (eh *ErrorHandler) RecoverFromPanic(context string) error {
	if r := recover(); r != nil {
		err := fmt.Errorf("panic recovered: %v", r)
		eh.logger.Error("Panic recovered", F("context", context), F("panic", r))
		return NewMCPError(ErrorTypeSession, "panic_recovered", 
			fmt.Sprintf("panic in %s: %v", context, r), err, nil)
	}
	return nil
}

// SafeExecute executes a function with panic recovery
func (eh *ErrorHandler) SafeExecute(context string, fn func() error) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = eh.RecoverFromPanic(context)
		}
	}()
	
	return fn()
}

// ValidateAndHandle validates input and handles validation errors
func (eh *ErrorHandler) ValidateAndHandle(validator func() error, context string, fields ...Field) error {
	if err := validator(); err != nil {
		return eh.Handle(WrapError(err, ErrorTypeValidation, "validation_failed", 
			fmt.Sprintf("validation failed in %s", context)), context, fields...)
	}
	return nil
}

// Global error handler instance
var globalErrorHandler *ErrorHandler

// SetGlobalErrorHandler sets the global error handler
func SetGlobalErrorHandler(handler *ErrorHandler) {
	globalErrorHandler = handler
}

// GetGlobalErrorHandler returns the global error handler, creating one if needed
func GetGlobalErrorHandler() *ErrorHandler {
	if globalErrorHandler == nil {
		globalErrorHandler = NewErrorHandler(GetGlobalLogger())
	}
	return globalErrorHandler
}

// Package-level error handling functions for convenience
func HandleError(err error, context string, fields ...Field) error {
	return GetGlobalErrorHandler().Handle(err, context, fields...)
}

func HandleErrorWithRecovery(err error, context string, recoveryFn func() error, fields ...Field) error {
	return GetGlobalErrorHandler().HandleWithRecovery(err, context, recoveryFn, fields...)
}

func SafeExecute(context string, fn func() error) error {
	return GetGlobalErrorHandler().SafeExecute(context, fn)
}