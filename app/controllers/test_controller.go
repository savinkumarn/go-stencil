package controllers

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/savinkumarn/go-stencil/app/helpers"
	"github.com/savinkumarn/go-stencil/dom/constants"
	"github.com/savinkumarn/go-stencil/dom/handlers"
	"github.com/savinkumarn/go-stencil/dom/models"
	"github.com/savinkumarn/go-stencil/utils"
)

// TestController handles HTTP requests for test endpoints
type TestController struct {
	testService *handlers.TestService
	helper      *helpers.ControllerHelper
}

// NewTestController creates a new instance of TestController
func NewTestController(testService *handlers.TestService) *TestController {
	return &TestController{
		testService: testService,
		helper:      helpers.NewControllerHelper("test_controller.go"),
	}
}

// CreateTest handles POST request to create a new test
func (c *TestController) CreateTest(w http.ResponseWriter, r *http.Request) {
	var ctx context.Context

	// Defer panic recovery
	defer func() {
		if err := c.helper.RecoverPanic(ctx); err != nil {
			if ctx == nil {
				c.helper.RespondError(w, context.TODO(), err, false)
			} else {
				c.helper.RespondError(w, ctx, err, false)
			}
		}
	}()

	// 1. Initialize request
	var err *utils.Exception
	ctx, err = c.helper.InitializeRequest(r, constants.CREATE_TEST_API)
	if err == nil {
		// 2. Parse request body
		var req models.CreateTestRequest
		if decodeErr := json.NewDecoder(r.Body).Decode(&req); decodeErr != nil {
			err = utils.NewException("BAD_REQUEST", "Invalid request body")
			c.helper.RespondError(w, ctx, err, true)
		} else {
			// 3. Call service
			var test *models.Test
			test, err = c.testService.CreateTest(ctx, &req)
			if err == nil {
				// 4. Send success response
				c.helper.RespondSuccess(w, ctx, test, http.StatusCreated)
			} else {
				// Service-level error
				c.helper.RespondError(w, ctx, err, true)
			}
		}
	} else {
		// App-level error
		c.helper.RespondError(w, context.TODO(), err, false)
	}
}

// GetTest handles GET request to retrieve a test by ID
func (c *TestController) GetTest(w http.ResponseWriter, r *http.Request) {
	var ctx context.Context

	// Defer panic recovery
	defer func() {
		if err := c.helper.RecoverPanic(ctx); err != nil {
			if ctx == nil {
				c.helper.RespondError(w, context.TODO(), err, false)
			} else {
				c.helper.RespondError(w, ctx, err, false)
			}
		}
	}()

	// 1. Initialize request
	var err *utils.Exception
	ctx, err = c.helper.InitializeRequest(r, constants.GET_TEST_API)
	if err == nil {
		// 2. Extract ID from query parameter
		id := r.URL.Query().Get("id")
		if id == "" {
			err = utils.NewException("BAD_REQUEST", "Test ID is required")
			c.helper.RespondError(w, ctx, err, true)
		} else {
			// 3. Call service
			var test *models.Test
			test, err = c.testService.GetTest(ctx, id)
			if err == nil {
				// 4. Send success response
				c.helper.RespondSuccess(w, ctx, test, http.StatusOK)
			} else {
				// Service-level error
				c.helper.RespondError(w, ctx, err, true)
			}
		}
	} else {
		// App-level error
		c.helper.RespondError(w, context.TODO(), err, false)
	}
}

// UpdateTest handles PUT request to update a test
func (c *TestController) UpdateTest(w http.ResponseWriter, r *http.Request) {
	var ctx context.Context

	// Defer panic recovery
	defer func() {
		if err := c.helper.RecoverPanic(ctx); err != nil {
			if ctx == nil {
				c.helper.RespondError(w, context.TODO(), err, false)
			} else {
				c.helper.RespondError(w, ctx, err, false)
			}
		}
	}()

	// 1. Initialize request
	var err *utils.Exception
	ctx, err = c.helper.InitializeRequest(r, constants.UPDATE_TEST_API)
	if err == nil {
		// 2. Extract ID from query parameter
		id := r.URL.Query().Get("id")
		if id == "" {
			err = utils.NewException("BAD_REQUEST", "Test ID is required")
			c.helper.RespondError(w, ctx, err, true)
		} else {
			// 3. Parse request body
			var req models.UpdateTestRequest
			if decodeErr := json.NewDecoder(r.Body).Decode(&req); decodeErr != nil {
				err = utils.NewException("BAD_REQUEST", "Invalid request body")
				c.helper.RespondError(w, ctx, err, true)
			} else {
				// 4. Call service
				var test *models.Test
				test, err = c.testService.UpdateTest(ctx, id, &req)
				if err == nil {
					// 5. Send success response
					c.helper.RespondSuccess(w, ctx, test, http.StatusOK)
				} else {
					// Service-level error
					c.helper.RespondError(w, ctx, err, true)
				}
			}
		}
	} else {
		// App-level error
		c.helper.RespondError(w, context.TODO(), err, false)
	}
}

// DeleteTest handles DELETE request to delete a test
func (c *TestController) DeleteTest(w http.ResponseWriter, r *http.Request) {
	var ctx context.Context

	// Defer panic recovery
	defer func() {
		if err := c.helper.RecoverPanic(ctx); err != nil {
			if ctx == nil {
				c.helper.RespondError(w, context.TODO(), err, false)
			} else {
				c.helper.RespondError(w, ctx, err, false)
			}
		}
	}()

	// 1. Initialize request
	var err *utils.Exception
	ctx, err = c.helper.InitializeRequest(r, constants.DELETE_TEST_API)
	if err == nil {
		// 2. Extract ID from query parameter
		id := r.URL.Query().Get("id")
		if id == "" {
			err = utils.NewException("BAD_REQUEST", "Test ID is required")
			c.helper.RespondError(w, ctx, err, true)
		} else {
			// 3. Call service
			err = c.testService.DeleteTest(ctx, id)
			if err == nil {
				// 4. Send success response
				response := map[string]string{
					"message": "Test deleted successfully",
				}
				c.helper.RespondSuccess(w, ctx, response, http.StatusOK)
			} else {
				// Service-level error
				c.helper.RespondError(w, ctx, err, true)
			}
		}
	} else {
		// App-level error
		c.helper.RespondError(w, context.TODO(), err, false)
	}
}

// ListTests handles GET request to retrieve all tests
func (c *TestController) ListTests(w http.ResponseWriter, r *http.Request) {
	var ctx context.Context

	// Defer panic recovery
	defer func() {
		if err := c.helper.RecoverPanic(ctx); err != nil {
			if ctx == nil {
				c.helper.RespondError(w, context.TODO(), err, false)
			} else {
				c.helper.RespondError(w, ctx, err, false)
			}
		}
	}()

	// 1. Initialize request
	var err *utils.Exception
	ctx, err = c.helper.InitializeRequest(r, constants.LIST_TESTS_API)
	if err == nil {
		// 2. Call service
		var tests []*models.Test
		tests, err = c.testService.ListTests(ctx)
		if err == nil {
			// 3. Send success response
			response := map[string]interface{}{
				"tests": tests,
				"count": len(tests),
			}
			c.helper.RespondSuccess(w, ctx, response, http.StatusOK)
		} else {
			// Service-level error
			c.helper.RespondError(w, ctx, err, true)
		}
	} else {
		// App-level error
		c.helper.RespondError(w, context.TODO(), err, false)
	}
}
