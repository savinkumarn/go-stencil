package utils

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"runtime"
	"time"
)

// LogLevel represents the severity of a log message
type LogLevel string

const (
	DEBUG LogLevel = "DEBUG"
	INFO  LogLevel = "INFO"
	WARN  LogLevel = "WARN"
	ERROR LogLevel = "ERROR"
	FATAL LogLevel = "FATAL"
)

// LogEntry represents a structured log entry
type LogEntry struct {
	Timestamp  string                 `json:"timestamp"`
	Level      string                 `json:"level"`
	LoggerName string                 `json:"loggername"`
	Trigger    string                 `json:"trigger,omitempty"`
	TraceID    string                 `json:"traceid,omitempty"`
	SpanID     string                 `json:"spanid,omitempty"`
	UserID     string                 `json:"userid,omitempty"`
	RequestID  string                 `json:"requestid,omitempty"`
	Message    string                 `json:"message"`
	Bookmarks  map[string]interface{} `json:"bookmarks,omitempty"`
	Info       interface{}            `json:"info,omitempty"`
	Error      *ErrorDetail           `json:"error,omitempty"`
}

// ErrorDetail represents error information in logs
type ErrorDetail struct {
	Message    string      `json:"message"`
	StackTrace string      `json:"stacktrace,omitempty"`
	Info       interface{} `json:"info,omitempty"`
}

// Logger provides structured JSON logging
type Logger struct {
	loggerName string
}

// NewLogger creates a new logger with the given logger name (typically filename)
func NewLogger(loggerName string) *Logger {
	return &Logger{
		loggerName: loggerName,
	}
}

// log writes a log entry to stdout
func (l *Logger) log(ctx context.Context, level LogLevel, message string, markers *Markers, info interface{}, err *Exception) {
	// Start with a map for dynamic JSON structure
	logMap := make(map[string]interface{})

	logMap["timestamp"] = time.Now().Format("2006-01-02T15:04:05.000Z07:00")
	logMap["level"] = string(level)
	logMap["loggername"] = l.loggerName
	logMap["message"] = message

	// Extract context values if available
	if ctx != nil {
		if traceID := GetTraceID(ctx); traceID != "" {
			logMap["traceid"] = traceID
		}
		if spanID := GetSpanID(ctx); spanID != "" {
			logMap["spanid"] = spanID
		}
		if userID := GetUserID(ctx); userID != "" {
			logMap["userid"] = userID
		}
		if requestID := GetRequestID(ctx); requestID != "" {
			logMap["requestid"] = requestID
		}
		if trigger := GetTrigger(ctx); trigger != "" {
			logMap["trigger"] = trigger
		}
	}

	// Merge markers directly into the root level
	if markers != nil {
		for key, value := range markers.Build() {
			logMap[key] = value
		}
	}

	// Add info if provided
	if info != nil {
		logMap["info"] = info
	}

	// Add error details if provided
	if err != nil {
		errorDetail := map[string]interface{}{
			"message": err.Message,
		}

		// Use stack trace from exception if available, otherwise capture it
		if level == ERROR || level == FATAL {
			if err.StackTrace != "" {
				errorDetail["stacktrace"] = err.StackTrace
			} else {
				errorDetail["stacktrace"] = captureStackTrace()
			}
		}

		logMap["error"] = errorDetail
	}

	// Marshal to JSON and write to stdout
	jsonBytes, marshalErr := json.Marshal(logMap)
	if marshalErr != nil {
		// Fallback to basic logging if JSON marshaling fails
		fmt.Fprintf(os.Stderr, "Failed to marshal log entry: %v\n", marshalErr)
		return
	}

	fmt.Println(string(jsonBytes))

	// Exit on FATAL
	if level == FATAL {
		os.Exit(1)
	}
}

// Debug logs a debug message
func (l *Logger) Debug(ctx context.Context, message string) {
	l.log(ctx, DEBUG, message, nil, nil, nil)
}

// DebugWithMarkers logs a debug message with markers
func (l *Logger) DebugWithMarkers(ctx context.Context, message string, markers *Markers) {
	l.log(ctx, DEBUG, message, markers, nil, nil)
}

// Info logs an info message
func (l *Logger) Info(ctx context.Context, message string) {
	l.log(ctx, INFO, message, nil, nil, nil)
}

// InfoWithMarkers logs an info message with markers
func (l *Logger) InfoWithMarkers(ctx context.Context, message string, markers *Markers) {
	l.log(ctx, INFO, message, markers, nil, nil)
}

// InfoWithData logs an info message with markers and additional data
func (l *Logger) InfoWithData(ctx context.Context, message string, markers *Markers, info interface{}) {
	l.log(ctx, INFO, message, markers, info, nil)
}

// Warn logs a warning message
func (l *Logger) Warn(ctx context.Context, message string) {
	l.log(ctx, WARN, message, nil, nil, nil)
}

// WarnWithMarkers logs a warning message with markers
func (l *Logger) WarnWithMarkers(ctx context.Context, message string, markers *Markers) {
	l.log(ctx, WARN, message, markers, nil, nil)
}

// Error logs an error message
func (l *Logger) Error(ctx context.Context, message string, err *Exception) {
	l.log(ctx, ERROR, message, nil, nil, err)
}

// ErrorWithMarkers logs an error message with markers
func (l *Logger) ErrorWithMarkers(ctx context.Context, message string, markers *Markers, err *Exception) {
	l.log(ctx, ERROR, message, markers, nil, err)
}

// Fatal logs a fatal message and exits
func (l *Logger) Fatal(ctx context.Context, message string, err *Exception) {
	l.log(ctx, FATAL, message, nil, nil, err)
}

// captureStackTrace captures the current stack trace
func captureStackTrace() string {
	const depth = 32
	var pcs [depth]uintptr
	n := runtime.Callers(3, pcs[:])
	frames := runtime.CallersFrames(pcs[:n])

	stackTrace := ""
	for {
		frame, more := frames.Next()
		stackTrace += fmt.Sprintf("%s\n\t%s:%d\n", frame.Function, frame.File, frame.Line)
		if !more {
			break
		}
	}
	return stackTrace
}