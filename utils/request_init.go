package utils

import (
	"context"
	"net/http"
	"regexp"
	"time"
)

var alphanumericRegex = regexp.MustCompile(`^[a-zA-Z0-9]+$`)

// InitializeRequest validates headers, generates request ID, and creates context
// Similar to request_init() in the reference Python code
func InitializeRequest(r *http.Request, trigger string) (context.Context, *Exception) {
	var ctx context.Context
	var exception *Exception

	// Validate x-b3-traceid
	traceID := r.Header.Get("x-b3-traceid")
	if traceID == "" {
		exception = NewException(MISSING_HEADER, "Missing required header: x-b3-traceid")
	} else if !isAlphanumeric(traceID) {
		exception = NewException(INVALID_HEADER, "Invalid header format: x-b3-traceid must be alphanumeric")
	} else {
		// Validate x-b3-spanid
		spanID := r.Header.Get("x-b3-spanid")
		if spanID == "" {
			exception = NewException(MISSING_HEADER, "Missing required header: x-b3-spanid")
		} else if !isAlphanumeric(spanID) {
			exception = NewException(INVALID_HEADER, "Invalid header format: x-b3-spanid must be alphanumeric")
		} else {
			// Validate user-id
			userID := r.Header.Get("user-id")
			if userID == "" {
				exception = NewException(MISSING_HEADER, "Missing required header: user-id")
			} else if !isAlphanumeric(userID) {
				exception = NewException(INVALID_HEADER, "Invalid header format: user-id must be alphanumeric")
			} else {
				// Generate request ID
				requestID := GenerateRequestID()

				// Capture request start time
				startTime := time.Now().UnixMilli()

				// Create context with all values
				ctx, _ = NewRequestContext(traceID, spanID, userID, requestID, trigger, startTime)
			}
		}
	}

	return ctx, exception
}

// isAlphanumeric checks if a string contains only alphanumeric characters
func isAlphanumeric(s string) bool {
	return alphanumericRegex.MatchString(s)
}
