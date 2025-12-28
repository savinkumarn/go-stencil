package helpers

import (
	"context"
	"fmt"
	"net/http"
	"runtime/debug"

	"github.com/savinkumarn/go-stencil/app/constants"
	"github.com/savinkumarn/go-stencil/utils"
)

// ControllerHelper provides utility methods for request and response handling
type ControllerHelper struct {
	logger *utils.Logger
}

// NewControllerHelper creates a new ControllerHelper instance
func NewControllerHelper(loggerName string) *ControllerHelper {
	return &ControllerHelper{
		logger: utils.NewLogger(loggerName),
	}
}

// InitializeRequest validates headers, generates request ID, and creates context
// Logs REQUEST_START bookmark after successful initialization
func (h *ControllerHelper) InitializeRequest(r *http.Request, trigger string) (context.Context, *utils.Exception) {
	var ctx context.Context
	var exception *utils.Exception

	ctx, err := utils.InitializeRequest(r, trigger)
	if err != nil {
		// Log initialization failure with REQUEST_ERR bookmark
		statusCode := utils.GetHTTPStatusCode(err)
		markers := utils.NewMarkers().
			Bookmark(constants.REQUEST_ERR).
			HTTPStatus(statusCode)
		h.logger.ErrorWithMarkers(context.TODO(), "Request initialization failed", markers, err)
		exception = err
	} else {
		// Log REQUEST_START after successful request initialization
		markers := utils.NewMarkers().Bookmark(constants.REQUEST_START)
		h.logger.InfoWithMarkers(ctx, "Request started", markers)
	}

	return ctx, exception
}

// RecoverPanic recovers from panics and converts them to custom exceptions
func (h *ControllerHelper) RecoverPanic(ctx context.Context) *utils.Exception {
	var exception *utils.Exception

	if r := recover(); r != nil {
		// Capture stack trace
		stackTrace := string(debug.Stack())

		// Convert panic to exception
		var message string
		switch v := r.(type) {
		case error:
			message = v.Error()
		case string:
			message = v
		default:
			message = fmt.Sprintf("%v", v)
		}

		exception = utils.NewException(utils.INTERNAL_SERVER_ERROR, message)

		// Log the panic with stack trace
		markers := utils.NewMarkers().
			Bookmark("PANIC_RECOVERED").
			Data("stacktrace", stackTrace)

		h.logger.ErrorWithMarkers(ctx, "Panic recovered in controller", markers, exception)
	}

	return exception
}

// RespondSuccess sends a successful JSON response with headers
// Logs REQUEST_SUCCESS bookmark with latency and status code
func (h *ControllerHelper) RespondSuccess(w http.ResponseWriter, ctx context.Context, data interface{}, statusCode int) {
	// Log REQUEST_SUCCESS with latency and status code
	markers := utils.NewMarkers().
		Bookmark(constants.REQUEST_SUCCESS).
		HTTPStatus(statusCode).
		Latency(utils.GetStartTime(ctx))

	h.logger.InfoWithMarkers(ctx, "Request completed successfully", markers)

	// Send response
	utils.RespondSuccess(w, ctx, data, statusCode)
}

// RespondError sends an error response
// includeHeaders determines if context headers should be set (true for service/handler errors, false for app-level errors)
// Logs REQUEST_ERR bookmark with status code and error response
func (h *ControllerHelper) RespondError(w http.ResponseWriter, ctx context.Context, err *utils.Exception, includeHeaders bool) {
	// Log REQUEST_ERR with appropriate status code and latency
	statusCode := utils.GetHTTPStatusCode(err)
	markers := utils.NewMarkers().
		Bookmark(constants.REQUEST_ERR).
		HTTPStatus(statusCode)

	// Add latency if context is available
	if includeHeaders && ctx != nil {
		markers.Latency(utils.GetStartTime(ctx))
	}

	h.logger.ErrorWithMarkers(ctx, "Request failed", markers, err)

	// Send error response
	utils.RespondError(w, ctx, err, includeHeaders)
}

// WithRecovery wraps a handler function with panic recovery
func (h *ControllerHelper) WithRecovery(handler func(w http.ResponseWriter, r *http.Request)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if err := h.RecoverPanic(context.TODO()); err != nil {
				// Respond with error without headers (panic is app-level error)
				h.RespondError(w, context.TODO(), err, false)
			}
		}()

		handler(w, r)
	}
}
