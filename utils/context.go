package utils

import "context"

// Context key type to avoid collisions
type contextKey string

// Context constants for storing request metadata
const (
	TraceIDKey   contextKey = "x-b3-traceid"
	SpanIDKey    contextKey = "x-b3-spanid"
	UserIDKey    contextKey = "user-id"
	RequestIDKey contextKey = "x-request-id"
	TriggerKey   contextKey = "trigger"
	StartTimeKey contextKey = "request-start-time"
)

// RequestContext holds all request-scoped data
type RequestContext struct {
	TraceID   string
	SpanID    string
	UserID    string
	RequestID string
	Trigger   string
	StartTime int64
}

// NewRequestContext creates a new RequestContext and returns a context.Context with values set
func NewRequestContext(traceID, spanID, userID, requestID, trigger string, startTime int64) (context.Context, *RequestContext) {
	ctx := context.Background()

	reqCtx := &RequestContext{
		TraceID:   traceID,
		SpanID:    spanID,
		UserID:    userID,
		RequestID: requestID,
		Trigger:   trigger,
		StartTime: startTime,
	}

	ctx = context.WithValue(ctx, TraceIDKey, traceID)
	ctx = context.WithValue(ctx, SpanIDKey, spanID)
	ctx = context.WithValue(ctx, UserIDKey, userID)
	ctx = context.WithValue(ctx, RequestIDKey, requestID)
	ctx = context.WithValue(ctx, TriggerKey, trigger)
	ctx = context.WithValue(ctx, StartTimeKey, startTime)

	return ctx, reqCtx
}

// GetTraceID retrieves trace ID from context
func GetTraceID(ctx context.Context) string {
	if val := ctx.Value(TraceIDKey); val != nil {
		return val.(string)
	}
	return ""
}

// GetSpanID retrieves span ID from context
func GetSpanID(ctx context.Context) string {
	if val := ctx.Value(SpanIDKey); val != nil {
		return val.(string)
	}
	return ""
}

// GetUserID retrieves user ID from context
func GetUserID(ctx context.Context) string {
	if val := ctx.Value(UserIDKey); val != nil {
		return val.(string)
	}
	return ""
}

// GetRequestID retrieves request ID from context
func GetRequestID(ctx context.Context) string {
	if val := ctx.Value(RequestIDKey); val != nil {
		return val.(string)
	}
	return ""
}

// GetTrigger retrieves trigger from context
func GetTrigger(ctx context.Context) string {
	if val := ctx.Value(TriggerKey); val != nil {
		return val.(string)
	}
	return ""
}

// GetStartTime retrieves start time from context
func GetStartTime(ctx context.Context) int64 {
	if val := ctx.Value(StartTimeKey); val != nil {
		return val.(int64)
	}
	return 0
}

// GetRequestContext extracts RequestContext from context.Context
func GetRequestContext(ctx context.Context) *RequestContext {
	return &RequestContext{
		TraceID:   GetTraceID(ctx),
		SpanID:    GetSpanID(ctx),
		UserID:    GetUserID(ctx),
		RequestID: GetRequestID(ctx),
		Trigger:   GetTrigger(ctx),
		StartTime: GetStartTime(ctx),
	}
}
