package utils

import (
	"context"
	"encoding/json"
	"net/http"
)

// RespondSuccess sends a successful JSON response with headers
// Similar to respond() in the reference Python code
func RespondSuccess(w http.ResponseWriter, ctx context.Context, data interface{}, statusCode int) {
	// Set response headers from context
	setResponseHeaders(w, ctx)

	// Set content type
	w.Header().Set("Content-Type", "application/json")

	// Set status code
	w.WriteHeader(statusCode)

	// Encode and send response
	if data != nil {
		json.NewEncoder(w).Encode(data)
	}
}

// RespondError sends an error response
// includeHeaders determines if context headers should be set (true for service/handler errors, false for app-level errors)
func RespondError(w http.ResponseWriter, ctx context.Context, err *Exception, includeHeaders bool) {
	// Set response headers only if includeHeaders is true (service/handler level errors)
	if includeHeaders && ctx != nil {
		setResponseHeaders(w, ctx)
	}

	// Determine HTTP status code from exception code
	statusCode := GetHTTPStatusCode(err)

	// Create error response
	errorResponse := map[string]string{
		"code":    err.Code,
		"message": err.Message,
	}

	// Set content type
	w.Header().Set("Content-Type", "application/json")

	// Set status code
	w.WriteHeader(statusCode)

	// Encode and send error response
	json.NewEncoder(w).Encode(errorResponse)
}

// setResponseHeaders sets all required headers from context
func setResponseHeaders(w http.ResponseWriter, ctx context.Context) {
	if ctx == nil {
		return
	}

	traceID := GetTraceID(ctx)
	if traceID != "" {
		w.Header().Set("x-b3-traceid", traceID)
	}

	spanID := GetSpanID(ctx)
	if spanID != "" {
		w.Header().Set("x-b3-spanid", spanID)
	}

	userID := GetUserID(ctx)
	if userID != "" {
		w.Header().Set("user-id", userID)
	}

	requestID := GetRequestID(ctx)
	if requestID != "" {
		w.Header().Set("x-request-id", requestID)
	}
}

// GetHTTPStatusCode maps exception to HTTP status code
func GetHTTPStatusCode(err *Exception) int {
	var code string
	if err != nil {
		code = err.Code
	} else {
		code = INTERNAL_SERVER_ERROR
	}

	switch code {
	case BAD_REQUEST, VALIDATION_FAILED, MISSING_HEADER, INVALID_HEADER:
		return http.StatusBadRequest
	case NOT_FOUND:
		return http.StatusNotFound
	case INTERNAL_SERVER_ERROR:
		return http.StatusInternalServerError
	default:
		return http.StatusInternalServerError
	}
}