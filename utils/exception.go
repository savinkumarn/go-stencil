package utils

import (
	"fmt"
	"runtime/debug"
)

// Exception represents a custom application exception
type Exception struct {
	Code       string
	Message    string
	StackTrace string // Stack trace captured at the source of the exception
}

// Error implements the error interface for Exception
func (e *Exception) Error() string {
	return fmt.Sprintf("[%s] %s", e.Code, e.Message)
}

// NewException creates a new Exception instance with stack trace captured at source
func NewException(code string, message string) *Exception {
	return &Exception{
		Code:       code,
		Message:    message,
		StackTrace: string(debug.Stack()),
	}
}

// Wrap wraps a generic error into an Exception with stack trace
// Similar to ZophyException.wrap() in the reference code
func Wrap(err error, code string) *Exception {
	if err == nil {
		return nil
	}

	// If it's already an Exception, return as is
	if exc, ok := err.(*Exception); ok {
		return exc
	}

	// Wrap generic error with stack trace
	return &Exception{
		Code:       code,
		Message:    err.Error(),
		StackTrace: string(debug.Stack()),
	}
}

// WrapWithMessage wraps an error with a custom message and stack trace
func WrapWithMessage(err error, code string, message string) *Exception {
	if err == nil {
		return nil
	}
	return &Exception{
		Code:       code,
		Message:    message,
		StackTrace: string(debug.Stack()),
	}
}

// Common exception codes
const (
	INTERNAL_SERVER_ERROR = "INTERNAL_SERVER_ERROR"
	VALIDATION_FAILED     = "VALIDATION_FAILED"
	NOT_FOUND             = "NOT_FOUND"
	BAD_REQUEST           = "BAD_REQUEST"
	MISSING_HEADER        = "MISSING_HEADER"
	INVALID_HEADER        = "INVALID_HEADER"
)
