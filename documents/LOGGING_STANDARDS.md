# Logging Standards Implementation Guide

## Overview

This document provides a comprehensive guide to the new logging standards implemented in the go-stencil project. The logging standards ensure consistent, traceable, and actionable log entries across all modules.

## Key Principles

1. **Module Isolation**: Each module has its own logging constants that are never cross-used
2. **Stack Trace Capture**: All exceptions capture stack traces at the source
3. **Structured Logging**: All logs are in JSON format with standardized fields
4. **Performance Tracking**: All entry/exit points log latency metrics

## Module-Specific Constants

### App Module (`app/constants/log_constants.go`)

These constants are used **exclusively** within the app module (controllers):

| Constant | Level | When Logged | Required Fields |
|----------|-------|-------------|-----------------|
| `REQUEST_START` | INFO | After request initialization | - |
| `REQUEST_SUCCESS` | INFO | After successful response | `http_status`, `latency_ms` |
| `REQUEST_ERR` | ERROR | When request fails | `http_status`, `latency_ms` (if available), `error` with stack trace |

### Dom Module (`dom/constants/log_constants.go`)

These constants are used **exclusively** within the dom module (handlers/services):

| Constant | Level | When Logged | Required Fields |
|----------|-------|-------------|-----------------|
| `HANDLER_START` | INFO | At handler method entry | - |
| `HANDLER_END` | INFO | At handler method completion | `latency_ms` |
| `HANDLER_ERR` | ERROR | When handler encounters error | `latency_ms`, `error` with stack trace |

## Implementation Components

### 1. App Module Components

#### `app/constants/log_constants.go`
Defines REQUEST_START, REQUEST_SUCCESS, REQUEST_ERR constants.

#### `app/helpers/controller_helper.go`
Updated to automatically log using the new standards:
- `InitializeRequest()` logs REQUEST_START or REQUEST_ERR
- `RespondSuccess()` logs REQUEST_SUCCESS with latency
- `RespondError()` logs REQUEST_ERR with status code and latency

### 2. Dom Module Components

#### `dom/constants/log_constants.go`
Defines HANDLER_START, HANDLER_END, HANDLER_ERR constants.

#### `dom/helpers/handler_helper.go` (NEW)
Provides utility methods for handler logging:
- `LogHandlerStart()` - Logs HANDLER_START
- `LogHandlerEnd()` - Logs HANDLER_END with latency
- `LogHandlerError()` - Logs HANDLER_ERR with latency and error

### 3. Utils Module Updates

#### `utils/exception.go`
Updated to capture stack traces at exception creation:
- `Exception` struct now includes `StackTrace` field
- `NewException()` captures stack trace using `debug.Stack()`
- `Wrap()` and `WrapWithMessage()` also capture stack traces

#### `utils/logger.go`
Updated to use stack traces from exceptions:
- Prefers `Exception.StackTrace` over runtime capture
- Falls back to runtime capture if exception doesn't have stack trace

#### `utils/response.go`
Added public `GetHTTPStatusCode()` function for status code mapping.

## Usage Patterns

### App Module (Controllers)

Controllers automatically get the new logging by using `ControllerHelper`:

```go
type MyController struct {
    service *handlers.MyService
    helper  *helpers.ControllerHelper
}

func NewMyController(service *handlers.MyService) *MyController {
    return &MyController{
        service: service,
        helper:  helpers.NewControllerHelper("my_controller.go"),
    }
}

func (c *MyController) HandleRequest(w http.ResponseWriter, r *http.Request) {
    var ctx context.Context

    // Panic recovery
    defer func() {
        if err := c.helper.RecoverPanic(ctx); err != nil {
            if ctx == nil {
                c.helper.RespondError(w, context.TODO(), err, false)
            } else {
                c.helper.RespondError(w, ctx, err, false)
            }
        }
    }()

    // Initialize request - automatically logs REQUEST_START or REQUEST_ERR
    var err *utils.Exception
    ctx, err = c.helper.InitializeRequest(r, constants.MY_API_TRIGGER)
    if err != nil {
        c.helper.RespondError(w, context.TODO(), err, false)
        return
    }

    // Call service
    result, err := c.service.ProcessRequest(ctx, requestData)
    if err != nil {
        // Logs REQUEST_ERR with latency
        c.helper.RespondError(w, ctx, err, true)
    } else {
        // Logs REQUEST_SUCCESS with latency and status code
        c.helper.RespondSuccess(w, ctx, result, http.StatusOK)
    }
}
```

### Dom Module (Handlers/Services)

Services need to add HandlerHelper and log at method boundaries:

```go
type MyService struct {
    dao           MyDAO
    logger        *utils.Logger
    handlerHelper *domHelpers.HandlerHelper
}

func NewMyService(dao MyDAO) *MyService {
    return &MyService{
        dao:           dao,
        logger:        utils.NewLogger("my_service.go"),
        handlerHelper: domHelpers.NewHandlerHelper("my_service.go"),
    }
}

func (s *MyService) ProcessRequest(ctx context.Context, req *Request) (*Result, *utils.Exception) {
    var result *Result
    var exception *utils.Exception
    startTime := time.Now()

    // Log HANDLER_START
    s.handlerHelper.LogHandlerStart(ctx, "ProcessRequest handler started")

    // Validation
    if req.ID == "" {
        exception = utils.NewException("VALIDATION_FAILED", "ID is required")
    } else {
        // Business logic
        var err *utils.Exception
        result, err = s.dao.GetData(ctx, req.ID)
        if err != nil {
            exception = err
        } else {
            // Additional processing...
            s.logger.InfoWithMarkers(ctx, "Request processed",
                utils.NewMarkers().Data("result_id", result.ID))
        }
    }

    // Log HANDLER_END or HANDLER_ERR
    if exception != nil {
        s.handlerHelper.LogHandlerError(ctx, "ProcessRequest handler failed", startTime, exception)
    } else {
        s.handlerHelper.LogHandlerEnd(ctx, "ProcessRequest handler completed", startTime)
    }

    return result, exception
}
```

## Log Output Examples

### Successful Request Flow

**1. REQUEST_START (App Module)**
```json
{
  "timestamp": "2025-12-28T10:15:30.123Z",
  "level": "INFO",
  "loggername": "test_controller.go",
  "trigger": "CREATE_TEST_API",
  "traceid": "abc123",
  "spanid": "xyz789",
  "userid": "user001",
  "requestid": "req-uuid-123",
  "message": "Request started",
  "bookmark": "REQUEST_START"
}
```

**2. HANDLER_START (Dom Module)**
```json
{
  "timestamp": "2025-12-28T10:15:30.125Z",
  "level": "INFO",
  "loggername": "test_service.go",
  "trigger": "CREATE_TEST_API",
  "traceid": "abc123",
  "spanid": "xyz789",
  "userid": "user001",
  "requestid": "req-uuid-123",
  "message": "CreateTest handler started",
  "bookmark": "HANDLER_START"
}
```

**3. HANDLER_END (Dom Module)**
```json
{
  "timestamp": "2025-12-28T10:15:30.148Z",
  "level": "INFO",
  "loggername": "test_service.go",
  "trigger": "CREATE_TEST_API",
  "traceid": "abc123",
  "spanid": "xyz789",
  "userid": "user001",
  "requestid": "req-uuid-123",
  "message": "CreateTest handler completed",
  "bookmark": "HANDLER_END",
  "latency": 23
}
```

**4. REQUEST_SUCCESS (App Module)**
```json
{
  "timestamp": "2025-12-28T10:15:30.155Z",
  "level": "INFO",
  "loggername": "test_controller.go",
  "trigger": "CREATE_TEST_API",
  "traceid": "abc123",
  "spanid": "xyz789",
  "userid": "user001",
  "requestid": "req-uuid-123",
  "message": "Request completed successfully",
  "bookmark": "REQUEST_SUCCESS",
  "httpstatus": 201,
  "latency": 32
}
```

### Failed Request Flow

**1. REQUEST_START**
```json
{
  "timestamp": "2025-12-28T10:20:15.100Z",
  "level": "INFO",
  "loggername": "test_controller.go",
  "trigger": "CREATE_TEST_API",
  "traceid": "def456",
  "spanid": "uvw012",
  "userid": "user002",
  "requestid": "req-uuid-456",
  "message": "Request started",
  "bookmark": "REQUEST_START"
}
```

**2. HANDLER_START**
```json
{
  "timestamp": "2025-12-28T10:20:15.102Z",
  "level": "INFO",
  "loggername": "test_service.go",
  "trigger": "CREATE_TEST_API",
  "traceid": "def456",
  "spanid": "uvw012",
  "userid": "user002",
  "requestid": "req-uuid-456",
  "message": "CreateTest handler started",
  "bookmark": "HANDLER_START"
}
```

**3. HANDLER_ERR (Dom Module)**
```json
{
  "timestamp": "2025-12-28T10:20:15.117Z",
  "level": "ERROR",
  "loggername": "test_service.go",
  "trigger": "CREATE_TEST_API",
  "traceid": "def456",
  "spanid": "uvw012",
  "userid": "user002",
  "requestid": "req-uuid-456",
  "message": "CreateTest handler failed",
  "bookmark": "HANDLER_ERR",
  "latency": 15,
  "error": {
    "message": "Test ID is required",
    "stacktrace": "goroutine 1 [running]:\nruntime/debug.Stack()\n\t/usr/local/go/src/runtime/debug/stack.go:24 +0x5e\n..."
  }
}
```

**4. REQUEST_ERR (App Module)**
```json
{
  "timestamp": "2025-12-28T10:20:15.120Z",
  "level": "ERROR",
  "loggername": "test_controller.go",
  "trigger": "CREATE_TEST_API",
  "traceid": "def456",
  "spanid": "uvw012",
  "userid": "user002",
  "requestid": "req-uuid-456",
  "message": "Request failed",
  "bookmark": "REQUEST_ERR",
  "httpstatus": 400,
  "latency": 20,
  "error": {
    "message": "Test ID is required",
    "stacktrace": "goroutine 1 [running]:\nruntime/debug.Stack()\n\t/usr/local/go/src/runtime/debug/stack.go:24 +0x5e\n..."
  }
}
```

## Migration Guide

### Updating Existing Controllers

1. Controllers using `ControllerHelper` automatically get the new logging
2. No code changes required - just rebuild

### Updating Existing Services/Handlers

1. Add import for dom/helpers:
   ```go
   import (
       "time"
       domHelpers "github.com/savinkumarn/go-stencil/dom/helpers"
   )
   ```

2. Add HandlerHelper to service struct:
   ```go
   type MyService struct {
       // existing fields...
       handlerHelper *domHelpers.HandlerHelper
   }
   ```

3. Initialize in constructor:
   ```go
   func NewMyService(...) *MyService {
       return &MyService{
           // existing initializations...
           handlerHelper: domHelpers.NewHandlerHelper("my_service.go"),
       }
   }
   ```

4. Update each handler method:
   ```go
   func (s *MyService) MyHandler(ctx context.Context, req *Request) (*Result, *utils.Exception) {
       var result *Result
       var exception *utils.Exception
       startTime := time.Now()  // Add this

       // Add HANDLER_START
       s.handlerHelper.LogHandlerStart(ctx, "MyHandler started")

       // ... existing business logic ...

       // Add HANDLER_END or HANDLER_ERR at the end
       if exception != nil {
           s.handlerHelper.LogHandlerError(ctx, "MyHandler failed", startTime, exception)
       } else {
           s.handlerHelper.LogHandlerEnd(ctx, "MyHandler completed", startTime)
       }

       return result, exception
   }
   ```

## Benefits

1. **Consistency**: Standardized logging across all modules
2. **Traceability**: Every request has clear start, end, and error markers
3. **Performance Monitoring**: Automatic latency tracking
4. **Debugging**: Stack traces captured at exception source
5. **Module Isolation**: Clear separation between app and domain logging

## Best Practices

1. Always log HANDLER_START at the beginning of service methods
2. Always log HANDLER_END or HANDLER_ERR before returning
3. Use the single entry, single exit pattern for cleaner logging
4. Don't skip helper methods - they provide consistent logging
5. Add business-specific bookmarks using the logger's InfoWithMarkers for additional context

## References

- [CODING_STANDARDS.md](../CODING_STANDARDS.md) - Full coding standards
- [app/constants/log_constants.go](../app/constants/log_constants.go) - App logging constants
- [dom/constants/log_constants.go](../dom/constants/log_constants.go) - Dom logging constants
- [app/helpers/controller_helper.go](../app/helpers/controller_helper.go) - Controller helper implementation
- [dom/helpers/handler_helper.go](../dom/helpers/handler_helper.go) - Handler helper implementation
