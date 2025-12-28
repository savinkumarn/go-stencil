package helpers

import (
	"context"
	"time"

	"github.com/savinkumarn/go-stencil/dom/constants"
	"github.com/savinkumarn/go-stencil/utils"
)

// HandlerHelper provides utility methods for handler/service logging
type HandlerHelper struct {
	logger *utils.Logger
}

// NewHandlerHelper creates a new HandlerHelper instance
func NewHandlerHelper(loggerName string) *HandlerHelper {
	return &HandlerHelper{
		logger: utils.NewLogger(loggerName),
	}
}

// LogHandlerStart logs the entry point of a handler/service method
// Logs HANDLER_START bookmark at INFO level
func (h *HandlerHelper) LogHandlerStart(ctx context.Context, message string) {
	markers := utils.NewMarkers().Bookmark(constants.HANDLER_START)
	h.logger.InfoWithMarkers(ctx, message, markers)
}

// LogHandlerEnd logs the successful completion of a handler/service method
// Logs HANDLER_END bookmark at INFO level with latency
func (h *HandlerHelper) LogHandlerEnd(ctx context.Context, message string, startTime time.Time) {
	markers := utils.NewMarkers().
		Bookmark(constants.HANDLER_END).
		Latency(startTime.UnixMilli())
	h.logger.InfoWithMarkers(ctx, message, markers)
}

// LogHandlerError logs an error in a handler/service method
// Logs HANDLER_ERR bookmark at ERROR level with latency and error details
func (h *HandlerHelper) LogHandlerError(ctx context.Context, message string, startTime time.Time, err *utils.Exception) {
	markers := utils.NewMarkers().
		Bookmark(constants.HANDLER_ERR).
		Latency(startTime.UnixMilli())
	h.logger.ErrorWithMarkers(ctx, message, markers, err)
}

// WithLogging wraps a handler function with automatic start/end logging
// Returns a function that logs HANDLER_START, executes the handler, and logs HANDLER_END or HANDLER_ERR
func (h *HandlerHelper) WithLogging(ctx context.Context, handlerName string, handler func() *utils.Exception) *utils.Exception {
	var err *utils.Exception
	startTime := time.Now()

	// Log handler start
	h.LogHandlerStart(ctx, handlerName+" started")

	// Execute handler
	err = handler()

	// Log handler end or error
	if err != nil {
		h.LogHandlerError(ctx, handlerName+" failed", startTime, err)
	} else {
		h.LogHandlerEnd(ctx, handlerName+" completed", startTime)
	}

	return err
}
