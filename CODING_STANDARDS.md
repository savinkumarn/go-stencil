# Go-Stencil Coding Standards

## Project Overview
Go-Stencil is a skeleton framework for building REST API servers in Go. This document defines the coding standards and architectural guidelines for the project.

## Module Architecture

The project follows a 4-module architecture:

### 1. **app** Module
- **Purpose**: Contains routers, controllers, and their helpers
- **Responsibilities**:
  - Define HTTP routes
  - Implement controllers that handle HTTP requests/responses
  - Route-specific middleware and helpers
  - HTTP request validation and response formatting

**Folder Structure:**
```
app/
├── controllers/     # HTTP request handlers
├── models/          # Request/Response DTOs
├── helpers/         # App-specific helper functions
└── constants/       # App-level constants
```

### 2. **dom** Module
- **Purpose**: Contains handlers and services (business logic)
- **Responsibilities**:
  - Implement business logic and domain operations
  - Process data and orchestrate calls to data access layer
  - Business rule validation
  - Service layer that controllers invoke

**Folder Structure:**
```
dom/
├── handlers/        # Business logic handlers/services
├── models/          # Domain models and entities
├── helpers/         # Domain-specific helper functions
└── constants/       # Domain-level constants (API triggers, etc.)
```

### 3. **da** Module
- **Purpose**: Contains connectors for external communication
- **Responsibilities**:
  - Database connectors and queries
  - External service API calls
  - Third-party endpoint integrations
  - Data access abstraction

**Folder Structure:**
```
da/
├── connectors/      # Database and external service connectors
├── models/          # Data access models (DAOs, DTOs)
├── helpers/         # Data access helper functions
└── constants/       # Database constants, query constants
```

### 4. **utils** Module
- **Purpose**: Common utilities and cross-cutting concerns
- **Responsibilities**:
  - Context setup and management
  - Logging utilities
  - Exception/error handling
  - Helper functions used across modules

**Note:** Utils module does not follow the folder structure as it contains cross-cutting concerns.

## General Standards

### Exception Handling
- **All exceptions must be custom exceptions** with the following structure:
  - `code`: String in ALL_CAPS (e.g., "INTERNAL_SERVER_ERROR", "VALIDATION_FAILED")
  - `message`: Descriptive error message
- Apps should always publish custom exceptions, not generic Go errors

### Server Configuration
- Default HTTP server port: **6789**
- Port should be configurable via environment variables or configuration files

### Logging
- **Format**: All logs must be in JSON format and streamed to stdout/stderr (not to files)
- **Required Fields**:
  - `timestamp`: ISO 8601 format with millisecond precision
  - `level`: Log level (INFO, DEBUG, WARN, ERROR, FATAL)
  - `loggername`: File name of the logger (e.g., "hello_controller.go")
  - `trigger`: API identifier constant in ALL_CAPS (e.g., "GET_HELLO_API")
  - `traceid`: From `x-b3-traceid` header
  - `spanid`: From `x-b3-spanid` header
  - `userid`: From `user-id` header
  - `requestid`: Generated UUID per request
  - `message`: Log message string
  - `bookmarks`: Key-value map for additional markers (latency, HTTP status, etc.)
  - `info`: Free-form JSON object for additional information (optional)
  - `error`: Error object with stack trace, message, and info (optional)

#### Module-Specific Logging Standards

**App Module Logging (Controllers)**

All constants are defined in `app/constants/log_constants.go` and are exclusive to the app module.

1. **REQUEST_START** - Logged at INFO level
   - When: After request initialization is complete and context is created
   - Location: In `InitializeRequest()` method of ControllerHelper
   - Purpose: Marks the beginning of request processing
   - Example:
     ```json
     {
       "level": "INFO",
       "bookmarks": {"REQUEST_START": "REQUEST_START"},
       "message": "Request started"
     }
     ```

2. **REQUEST_SUCCESS** - Logged at INFO level
   - When: After successful response is sent to client
   - Location: In `RespondSuccess()` method of ControllerHelper
   - Required bookmarks: HTTP status code, latency (milliseconds)
   - Purpose: Marks successful completion of request with performance metrics
   - Example:
     ```json
     {
       "level": "INFO",
       "bookmarks": {
         "REQUEST_SUCCESS": "REQUEST_SUCCESS",
         "http_status": 200,
         "latency_ms": 45
       },
       "message": "Request completed successfully"
     }
     ```

3. **REQUEST_ERR** - Logged at ERROR level
   - When: When request processing fails (app-level or service-level error)
   - Location: In `RespondError()` method of ControllerHelper
   - Required bookmarks: HTTP status code, latency (if context available)
   - Required error field: Exception with stack trace
   - Purpose: Captures request failures with error details and status code
   - Example:
     ```json
     {
       "level": "ERROR",
       "bookmarks": {
         "REQUEST_ERR": "REQUEST_ERR",
         "http_status": 400,
         "latency_ms": 12
       },
       "message": "Request failed",
       "error": {
         "message": "Test ID is required",
         "stacktrace": "goroutine 1 [running]:\n..."
       }
     }
     ```

**Dom Module Logging (Handlers/Services)**

All constants are defined in `dom/constants/log_constants.go` and are exclusive to the dom module.

1. **HANDLER_START** - Logged at INFO level
   - When: At the entry point of a handler/service method
   - Location: Beginning of each handler method in services
   - Purpose: Marks the beginning of business logic execution
   - Example:
     ```json
     {
       "level": "INFO",
       "bookmarks": {"HANDLER_START": "HANDLER_START"},
       "message": "CreateTest handler started"
     }
     ```

2. **HANDLER_END** - Logged at INFO level
   - When: At successful completion of a handler/service method
   - Location: End of each handler method (before return)
   - Required bookmarks: Latency (milliseconds)
   - Purpose: Marks successful completion of business logic with performance metrics
   - Example:
     ```json
     {
       "level": "INFO",
       "bookmarks": {
         "HANDLER_END": "HANDLER_END",
         "latency_ms": 23
       },
       "message": "CreateTest handler completed"
     }
     ```

3. **HANDLER_ERR** - Logged at ERROR level
   - When: When handler/service encounters an error or exception
   - Location: End of each handler method (before return on error path)
   - Required bookmarks: Latency (milliseconds)
   - Required error field: Exception with stack trace
   - Purpose: Captures business logic failures with error details and latency
   - Example:
     ```json
     {
       "level": "ERROR",
       "bookmarks": {
         "HANDLER_ERR": "HANDLER_ERR",
         "latency_ms": 15
       },
       "message": "CreateTest handler failed",
       "error": {
         "message": "Test ID is required",
         "stacktrace": "goroutine 1 [running]:\n..."
       }
     }
     ```

**Stack Trace Capture**

- All exceptions automatically capture stack traces at the source using `debug.Stack()`
- Stack traces are stored in the `Exception.StackTrace` field
- Stack traces are logged in the `error.stacktrace` field of log entries
- This provides precise error location tracking for debugging

**Implementation Pattern**

App Module (Controllers):
```go
// Using ControllerHelper (which automatically logs REQUEST_START, REQUEST_SUCCESS, REQUEST_ERR)
ctx, err := c.helper.InitializeRequest(r, constants.CREATE_TEST_API) // Logs REQUEST_START
if err != nil {
    c.helper.RespondError(w, ctx, err, false) // Logs REQUEST_ERR
    return
}

result, err := c.service.Method(ctx, data)
if err != nil {
    c.helper.RespondError(w, ctx, err, true) // Logs REQUEST_ERR
} else {
    c.helper.RespondSuccess(w, ctx, result, http.StatusOK) // Logs REQUEST_SUCCESS
}
```

Dom Module (Handlers/Services):
```go
func (s *Service) CreateTest(ctx context.Context, req *Request) (*Result, *utils.Exception) {
    var result *Result
    var exception *utils.Exception
    startTime := time.Now()

    // Log HANDLER_START
    s.handlerHelper.LogHandlerStart(ctx, "CreateTest handler started")

    // Business logic here
    if validation_fails {
        exception = utils.NewException("VALIDATION_FAILED", "Error message")
    } else {
        // Process...
    }

    // Log HANDLER_END or HANDLER_ERR
    if exception != nil {
        s.handlerHelper.LogHandlerError(ctx, "CreateTest handler failed", startTime, exception)
    } else {
        s.handlerHelper.LogHandlerEnd(ctx, "CreateTest handler completed", startTime)
    }

    return result, exception
}
```

### HTTP Request/Response Standards

#### Mandatory Headers
All HTTP requests **must** include the following headers:
- `x-b3-traceid`: Alphanumeric, non-empty trace ID
- `x-b3-spanid`: Alphanumeric, non-empty span ID
- `user-id`: Alphanumeric, non-empty user identifier

Missing or invalid headers should result in immediate exception with appropriate error code.

#### Request Initialization
Every request must:
1. Validate mandatory headers (x-b3-traceid, x-b3-spanid, user-id)
2. Generate a unique request ID (UUID)
3. Create request context with all 4 headers (3 received + 1 generated)
4. Store context for access throughout request lifetime

#### Response Headers
All HTTP responses must include:
- All headers received in the request (x-b3-traceid, x-b3-spanid, user-id)
- Generated request ID header (x-request-id)

**Exception**: If error occurs at app module level (before service/handler), headers may not be set in error response.

#### Request Handler Pattern
Controllers should follow this pattern:
```go
func (c *Controller) HandleRequest(w http.ResponseWriter, r *http.Request) {
    // 1. Initialize request (validate headers, create context)
    ctx, err := InitializeRequest(r)
    if err != nil {
        RespondWithError(w, err, false) // false = app-level error
        return
    }

    // 2. Call service/handler with context
    data, err := c.service.Process(ctx, requestData)
    if err != nil {
        RespondWithError(w, err, true) // true = service-level error
        return
    }

    // 3. Prepare and send response with headers
    Respond(w, ctx, data)
}
```

## Code Organization Principles
- Each module should maintain clear separation of concerns
- Dependencies flow: app → dom → da
- Utils can be used by any module
- Avoid circular dependencies between modules

### Folder Organization Rules

Each module (app, dom, da) **must** follow a standardized folder structure with unique package names per subdirectory:

#### Required Folders

1. **controllers/** (app only) OR **handlers/** (dom only) OR **connectors/** (da only)
   - Primary business logic components for the module
   - **app/controllers**: HTTP request handlers (package: `controllers`)
   - **dom/handlers**: Business logic services (package: `handlers`)
   - **da/connectors**: Database and external service connectors (package: `connectors`)

2. **models/**
   - Data structures and types specific to the module
   - **app/models**: Request/Response DTOs (package: `models`)
   - **dom/models**: Domain entities and business models (package: `models`)
   - **da/models**: Data access objects, database models (package: `models`) - *Optional, use connectors for DAOs*

3. **helpers/**
   - Helper functions specific to the module
   - **app/helpers**: Request/response helpers, validation helpers (package: `helpers`)
   - **dom/helpers**: Business logic helpers, calculation utilities (package: `helpers`)
   - **da/helpers**: Query builders, connection helpers (package: `helpers`)

4. **constants/**
   - Module-specific constants
   - **app/constants**: HTTP status codes, route paths (package: `constants`)
   - **dom/constants**: API trigger identifiers, business rule constants (package: `constants`)
   - **da/constants**: Database table names, query constants (package: `constants`)

#### Module Structure Examples

```
app/
├── router.go                          # Route configuration (package: app)
├── controllers/
│   ├── hello_controller.go            # Hello endpoint controller (package: controllers)
│   └── test_controller.go             # Test CRUD controller (package: controllers)
├── helpers/
│   ├── request_helper.go              # Request initialization helper (package: helpers)
│   └── response_helper.go             # Response formatting helper (package: helpers)
└── models/
    └── request_models.go              # Request/Response DTOs (package: models)

dom/
├── handlers/
│   ├── hello_service.go               # Hello business logic (package: handlers)
│   └── test_service.go                # Test business logic (package: handlers)
├── models/
│   └── test_model.go                  # Test domain models (package: models)
└── constants/
    └── api_constants.go               # API trigger constants (package: constants)

da/
├── connectors/
│   ├── db_connector.go                # DBConnector interface (package: connectors)
│   ├── db_config.go                   # Database configuration (package: connectors)
│   ├── db_connector_factory.go        # Factory for creating connectors (package: connectors)
│   ├── postgres_connector.go          # PostgreSQL implementation (package: connectors)
│   └── test_dao.go                    # Test table data access (package: connectors)
└── models/
    └── db_models.go                   # Database-specific models (package: models)
```

#### Package Naming Convention

**CRITICAL**: Each subdirectory must have a unique package name:
- `app/controllers/` → `package controllers`
- `app/helpers/` → `package helpers`
- `dom/handlers/` → `package handlers`
- `dom/models/` → `package models`
- `dom/constants/` → `package constants`
- `da/connectors/` → `package connectors`

#### Import Examples

```go
// In app/router.go
package app

import (
    "github.com/savinkumarn/go-stencil/app/controllers"
    "github.com/savinkumarn/go-stencil/da/connectors"
    "github.com/savinkumarn/go-stencil/dom/handlers"
)

func NewRouter(dbConnector connectors.DBConnector) *Router {
    testDAO := connectors.NewTestDAO(dbConnector)
    testService := handlers.NewTestService(testDAO)
    return &Router{
        helloController: controllers.NewHelloController(),
        testController:  controllers.NewTestController(testService),
    }
}
```

```go
// In app/controllers/test_controller.go
package controllers

import (
    "github.com/savinkumarn/go-stencil/app/helpers"
    "github.com/savinkumarn/go-stencil/dom/constants"
    "github.com/savinkumarn/go-stencil/dom/handlers"
    "github.com/savinkumarn/go-stencil/dom/models"
)

func (c *TestController) CreateTest(w http.ResponseWriter, r *http.Request) {
    ctx, err := c.requestHelper.InitializeRequest(r, constants.CREATE_TEST_API)
    // ...
    var req models.CreateTestRequest
    test, err := c.testService.CreateTest(ctx, &req)
}
```

## Test Organization

### Test Module Structure
All test files are organized in the `tests/` directory, mirroring the source code structure:

```
tests/
├── app/           # Controller and router tests
├── dom/           # Service and handler tests
├── utils/         # Utility function tests
└── da/            # Data access connector tests (future)
```

### Test File Naming and Packages
- Test files should be named `*_test.go`
- Use package name with `_test` suffix (e.g., `package app_test`, `package utils_test`)
- This enforces testing public APIs only and prevents access to internal implementation

### Test Guidelines
- Write unit tests for all public functions and methods
- Test both success and error cases
- Use table-driven tests where appropriate
- Mock external dependencies when testing business logic
- Ensure tests are independent and can run in any order

### Running Tests
```bash
# Run all tests
go test ./tests/...

# Run tests for specific module
go test ./tests/app/...
go test ./tests/dom/...
go test ./tests/utils/...

# Run with verbose output
go test ./tests/... -v

# Run with coverage
go test ./tests/... -cover
```

### Test Coverage Requirements
- Aim for high test coverage of business logic
- All new features must include corresponding tests
- All bug fixes should include regression tests

## Helper Classes

### Request Helper (`RequestHelper`)
Located in `app/request_helper.go`, provides utilities for request handling:

**Methods:**
- `InitializeRequest(r *http.Request, trigger string)` - Validates headers, generates request ID, creates context
- `RecoverPanic(ctx context.Context)` - Converts panics to custom exceptions
- `WithRecovery(handler)` - Wraps handler functions with panic recovery

**Usage in Controllers:**
```go
type MyController struct {
    requestHelper  *RequestHelper
    responseHelper *ResponseHelper
    // ... other dependencies
}

func NewMyController() *MyController {
    requestHelper := NewRequestHelper("my_controller.go")
    return &MyController{
        requestHelper:  requestHelper,
        responseHelper: NewResponseHelper(requestHelper.logger),
    }
}
```

### Response Helper (`ResponseHelper`)
Located in `app/response_helper.go`, provides utilities for HTTP responses:

**Methods:**
- `RespondSuccess(w, ctx, data, statusCode)` - Sends successful response with headers and logging
- `RespondError(w, ctx, err, includeHeaders)` - Sends error response with appropriate logging

**Parameters:**
- `includeHeaders`: `true` for service/handler level errors (includes headers), `false` for app-level errors

### Error Handling and Panic Recovery

#### Controller Pattern with Panic Recovery
All controller methods should follow this pattern:

```go
func (c *MyController) HandleRequest(w http.ResponseWriter, r *http.Request) {
    var ctx context.Context

    // Defer panic recovery
    defer func() {
        if err := c.requestHelper.RecoverPanic(ctx); err != nil {
            if ctx == nil {
                c.responseHelper.RespondError(w, context.TODO(), err, false)
            } else {
                c.responseHelper.RespondError(w, ctx, err, false)
            }
        }
    }()

    // 1. Initialize request
    var err *utils.Exception
    ctx, err = c.requestHelper.InitializeRequest(r, TRIGGER_CONSTANT)
    if err != nil {
        c.responseHelper.RespondError(w, context.TODO(), err, false)
        return
    }

    // 2. Call service with context
    result, err := c.service.Process(ctx, data)
    if err != nil {
        c.responseHelper.RespondError(w, ctx, err, true)
        return
    }

    // 3. Send success response
    c.responseHelper.RespondSuccess(w, ctx, result, http.StatusOK)
}
```

#### Panic Handling Rules
- All controller methods must include panic recovery via `defer`
- Panics are automatically converted to `INTERNAL_SERVER_ERROR` exceptions
- Stack traces are captured and logged for debugging
- Panic errors are treated as app-level errors (no headers in response)

#### Error Response Levels
1. **App-level errors** (`includeHeaders = false`):
   - Header validation failures
   - Panics/unhandled exceptions
   - Request initialization errors
   - No context headers in response

2. **Service/Handler-level errors** (`includeHeaders = true`):
   - Business logic failures
   - Data validation errors
   - External service errors
   - Context headers included in response

## Method Design Principles

### Single Entry, Single Exit (SESE)
- **All methods must have a single point of entry and a single point of exit**
- Only **one return statement** is allowed per method
- Exceptions can be thrown/returned at any point for error handling
- Use variables to store results and return at the end of the method

#### Good Example:
```go
func (s *Service) ProcessUser(ctx context.Context, userID int) (*User, *utils.Exception) {
    var user *User
    var err *utils.Exception

    if userID <= 0 {
        err = utils.NewException("INVALID_USER_ID", "User ID must be positive")
    } else {
        user, err = s.repository.GetUser(ctx, userID)
        if err == nil && user.IsActive {
            user.LastAccessTime = time.Now()
            _, err = s.repository.UpdateUser(ctx, user)
        }
    }

    return user, err
}
```

#### Bad Example (Multiple Returns):
```go
func (s *Service) ProcessUser(ctx context.Context, userID int) (*User, *utils.Exception) {
    if userID <= 0 {
        return nil, utils.NewException("INVALID_USER_ID", "User ID must be positive")
    }

    user, err := s.repository.GetUser(ctx, userID)
    if err != nil {
        return nil, err
    }

    if user.IsActive {
        user.LastAccessTime = time.Now()
        _, err = s.repository.UpdateUser(ctx, user)
        if err != nil {
            return nil, err
        }
    }

    return user, nil
}
```

#### Benefits:
- Improved code readability and maintainability
- Easier debugging with single breakpoint at return
- Clear flow control throughout the method
- Simplified resource cleanup (defers work predictably)
- Consistent error handling patterns

## Additional Rules
(This section will be updated as new coding standards are defined)
