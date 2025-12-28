package app_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/savinkumarn/go-stencil/app/controllers"
	"github.com/savinkumarn/go-stencil/dom/handlers"
	"github.com/savinkumarn/go-stencil/dom/models"
	"github.com/savinkumarn/go-stencil/utils"
)

// MockTestDAO implements the TestDAO interface for controller testing
type MockTestDAO struct {
	createFunc  func(ctx context.Context, test *models.Test) *utils.Exception
	getByIDFunc func(ctx context.Context, id string) (*models.Test, *utils.Exception)
	updateFunc  func(ctx context.Context, id string, name string) *utils.Exception
	deleteFunc  func(ctx context.Context, id string) *utils.Exception
	getAllFunc  func(ctx context.Context) ([]*models.Test, *utils.Exception)
}

func (m *MockTestDAO) Create(ctx context.Context, test *models.Test) *utils.Exception {
	if m.createFunc != nil {
		return m.createFunc(ctx, test)
	}
	return nil
}

func (m *MockTestDAO) GetByID(ctx context.Context, id string) (*models.Test, *utils.Exception) {
	if m.getByIDFunc != nil {
		return m.getByIDFunc(ctx, id)
	}
	return &models.Test{ID: id, Name: "Test"}, nil
}

func (m *MockTestDAO) Update(ctx context.Context, id string, name string) *utils.Exception {
	if m.updateFunc != nil {
		return m.updateFunc(ctx, id, name)
	}
	return nil
}

func (m *MockTestDAO) Delete(ctx context.Context, id string) *utils.Exception {
	if m.deleteFunc != nil {
		return m.deleteFunc(ctx, id)
	}
	return nil
}

func (m *MockTestDAO) GetAll(ctx context.Context) ([]*models.Test, *utils.Exception) {
	if m.getAllFunc != nil {
		return m.getAllFunc(ctx)
	}
	return []*models.Test{}, nil
}

// Helper function to create request with valid headers
func createRequestWithHeaders(method, url string, body []byte) *http.Request {
	var req *http.Request
	if body != nil {
		req = httptest.NewRequest(method, url, bytes.NewBuffer(body))
	} else {
		req = httptest.NewRequest(method, url, nil)
	}
	req.Header.Set("x-b3-traceid", "trace123")
	req.Header.Set("x-b3-spanid", "span456")
	req.Header.Set("user-id", "user789")
	return req
}

// TestCreateTest_Success tests successful test creation
func TestCreateTest_Success(t *testing.T) {
	mockDAO := &MockTestDAO{
		createFunc: func(ctx context.Context, test *models.Test) *utils.Exception {
			return nil
		},
	}

	service := handlers.NewTestService(mockDAO)
	controller := controllers.NewTestController(service)

	requestBody := map[string]string{
		"id":   "test123",
		"name": "Test Item",
	}
	bodyBytes, _ := json.Marshal(requestBody)

	req := createRequestWithHeaders(http.MethodPost, "/test/create", bodyBytes)
	rr := httptest.NewRecorder()

	controller.CreateTest(rr, req)

	// Check status code
	if status := rr.Code; status != http.StatusCreated {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusCreated)
	}

	// Check response headers are set
	if traceID := rr.Header().Get("x-b3-traceid"); traceID != "trace123" {
		t.Errorf("expected x-b3-traceid header 'trace123', got '%s'", traceID)
	}

	// Check response body
	var test models.Test
	if err := json.NewDecoder(rr.Body).Decode(&test); err != nil {
		t.Fatalf("could not decode response: %v", err)
	}

	if test.ID != "test123" {
		t.Errorf("expected test ID 'test123', got '%s'", test.ID)
	}

	if test.Name != "Test Item" {
		t.Errorf("expected test name 'Test Item', got '%s'", test.Name)
	}
}

// TestCreateTest_MissingHeaders tests request with missing headers
func TestCreateTest_MissingHeaders(t *testing.T) {
	mockDAO := &MockTestDAO{}
	service := handlers.NewTestService(mockDAO)
	controller := controllers.NewTestController(service)

	requestBody := map[string]string{
		"id":   "test123",
		"name": "Test Item",
	}
	bodyBytes, _ := json.Marshal(requestBody)

	// Request without headers
	req := httptest.NewRequest(http.MethodPost, "/test/create", bytes.NewBuffer(bodyBytes))
	rr := httptest.NewRecorder()

	controller.CreateTest(rr, req)

	// Check status code
	if status := rr.Code; status != http.StatusBadRequest {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusBadRequest)
	}

	// Check that headers are NOT set (app-level error)
	if traceID := rr.Header().Get("x-b3-traceid"); traceID != "" {
		t.Error("expected x-b3-traceid header to NOT be set for app-level error")
	}

	// Check error response
	var errorResponse map[string]string
	if err := json.NewDecoder(rr.Body).Decode(&errorResponse); err != nil {
		t.Fatalf("could not decode error response: %v", err)
	}

	if code := errorResponse["code"]; code != "MISSING_HEADER" {
		t.Errorf("expected error code 'MISSING_HEADER', got '%s'", code)
	}
}

// TestCreateTest_InvalidRequestBody tests invalid JSON body
func TestCreateTest_InvalidRequestBody(t *testing.T) {
	mockDAO := &MockTestDAO{}
	service := handlers.NewTestService(mockDAO)
	controller := controllers.NewTestController(service)

	// Invalid JSON
	bodyBytes := []byte("{invalid json")

	req := createRequestWithHeaders(http.MethodPost, "/test/create", bodyBytes)
	rr := httptest.NewRecorder()

	controller.CreateTest(rr, req)

	// Check status code
	if status := rr.Code; status != http.StatusBadRequest {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusBadRequest)
	}

	// Headers should be set (service-level error after initialization)
	if traceID := rr.Header().Get("x-b3-traceid"); traceID != "trace123" {
		t.Error("expected x-b3-traceid header to be set for service-level error")
	}

	var errorResponse map[string]string
	json.NewDecoder(rr.Body).Decode(&errorResponse)

	if code := errorResponse["code"]; code != "BAD_REQUEST" {
		t.Errorf("expected error code 'BAD_REQUEST', got '%s'", code)
	}
}

// TestCreateTest_ServiceError tests service layer error
func TestCreateTest_ServiceError(t *testing.T) {
	mockDAO := &MockTestDAO{
		createFunc: func(ctx context.Context, test *models.Test) *utils.Exception {
			return utils.NewException("VALIDATION_FAILED", "Test ID already exists")
		},
	}

	service := handlers.NewTestService(mockDAO)
	controller := controllers.NewTestController(service)

	requestBody := map[string]string{
		"id":   "test123",
		"name": "Test Item",
	}
	bodyBytes, _ := json.Marshal(requestBody)

	req := createRequestWithHeaders(http.MethodPost, "/test/create", bodyBytes)
	rr := httptest.NewRecorder()

	controller.CreateTest(rr, req)

	// Check status code
	if status := rr.Code; status != http.StatusBadRequest {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusBadRequest)
	}

	// Headers should be set (service-level error)
	if traceID := rr.Header().Get("x-b3-traceid"); traceID != "trace123" {
		t.Error("expected x-b3-traceid header to be set for service-level error")
	}

	var errorResponse map[string]string
	json.NewDecoder(rr.Body).Decode(&errorResponse)

	if code := errorResponse["code"]; code != "VALIDATION_FAILED" {
		t.Errorf("expected error code 'VALIDATION_FAILED', got '%s'", code)
	}

	if msg := errorResponse["message"]; msg != "Test ID already exists" {
		t.Errorf("expected error message 'Test ID already exists', got '%s'", msg)
	}
}

// TestGetTest_Success tests successful test retrieval
func TestGetTest_Success(t *testing.T) {
	mockDAO := &MockTestDAO{
		getByIDFunc: func(ctx context.Context, id string) (*models.Test, *utils.Exception) {
			return &models.Test{ID: id, Name: "Retrieved Test"}, nil
		},
	}

	service := handlers.NewTestService(mockDAO)
	controller := controllers.NewTestController(service)

	req := createRequestWithHeaders(http.MethodGet, "/test/get?id=test123", nil)
	rr := httptest.NewRecorder()

	controller.GetTest(rr, req)

	// Check status code
	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}

	// Check response body
	var test models.Test
	if err := json.NewDecoder(rr.Body).Decode(&test); err != nil {
		t.Fatalf("could not decode response: %v", err)
	}

	if test.ID != "test123" {
		t.Errorf("expected test ID 'test123', got '%s'", test.ID)
	}
}

// TestGetTest_MissingID tests request without ID parameter
func TestGetTest_MissingID(t *testing.T) {
	mockDAO := &MockTestDAO{}
	service := handlers.NewTestService(mockDAO)
	controller := controllers.NewTestController(service)

	req := createRequestWithHeaders(http.MethodGet, "/test/get", nil)
	rr := httptest.NewRecorder()

	controller.GetTest(rr, req)

	// Check status code
	if status := rr.Code; status != http.StatusBadRequest {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusBadRequest)
	}

	var errorResponse map[string]string
	json.NewDecoder(rr.Body).Decode(&errorResponse)

	if code := errorResponse["code"]; code != "BAD_REQUEST" {
		t.Errorf("expected error code 'BAD_REQUEST', got '%s'", code)
	}
}

// TestGetTest_NotFound tests handling of not found error
func TestGetTest_NotFound(t *testing.T) {
	mockDAO := &MockTestDAO{
		getByIDFunc: func(ctx context.Context, id string) (*models.Test, *utils.Exception) {
			return nil, utils.NewException("NOT_FOUND", "Test not found")
		},
	}

	service := handlers.NewTestService(mockDAO)
	controller := controllers.NewTestController(service)

	req := createRequestWithHeaders(http.MethodGet, "/test/get?id=nonexistent", nil)
	rr := httptest.NewRecorder()

	controller.GetTest(rr, req)

	// Check status code
	if status := rr.Code; status != http.StatusNotFound {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusNotFound)
	}

	var errorResponse map[string]string
	json.NewDecoder(rr.Body).Decode(&errorResponse)

	if code := errorResponse["code"]; code != "NOT_FOUND" {
		t.Errorf("expected error code 'NOT_FOUND', got '%s'", code)
	}
}

// TestUpdateTest_Success tests successful test update
func TestUpdateTest_Success(t *testing.T) {
	mockDAO := &MockTestDAO{
		updateFunc: func(ctx context.Context, id string, name string) *utils.Exception {
			return nil
		},
		getByIDFunc: func(ctx context.Context, id string) (*models.Test, *utils.Exception) {
			return &models.Test{ID: id, Name: "Updated Test"}, nil
		},
	}

	service := handlers.NewTestService(mockDAO)
	controller := controllers.NewTestController(service)

	requestBody := map[string]string{
		"name": "Updated Test",
	}
	bodyBytes, _ := json.Marshal(requestBody)

	req := createRequestWithHeaders(http.MethodPut, "/test/update?id=test123", bodyBytes)
	rr := httptest.NewRecorder()

	controller.UpdateTest(rr, req)

	// Check status code
	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}

	// Check response body
	var test models.Test
	if err := json.NewDecoder(rr.Body).Decode(&test); err != nil {
		t.Fatalf("could not decode response: %v", err)
	}

	if test.Name != "Updated Test" {
		t.Errorf("expected test name 'Updated Test', got '%s'", test.Name)
	}
}

// TestUpdateTest_MissingID tests update without ID
func TestUpdateTest_MissingID(t *testing.T) {
	mockDAO := &MockTestDAO{}
	service := handlers.NewTestService(mockDAO)
	controller := controllers.NewTestController(service)

	requestBody := map[string]string{
		"name": "Updated Test",
	}
	bodyBytes, _ := json.Marshal(requestBody)

	req := createRequestWithHeaders(http.MethodPut, "/test/update", bodyBytes)
	rr := httptest.NewRecorder()

	controller.UpdateTest(rr, req)

	// Check status code
	if status := rr.Code; status != http.StatusBadRequest {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusBadRequest)
	}
}

// TestDeleteTest_Success tests successful test deletion
func TestDeleteTest_Success(t *testing.T) {
	mockDAO := &MockTestDAO{
		deleteFunc: func(ctx context.Context, id string) *utils.Exception {
			return nil
		},
	}

	service := handlers.NewTestService(mockDAO)
	controller := controllers.NewTestController(service)

	req := createRequestWithHeaders(http.MethodDelete, "/test/delete?id=test123", nil)
	rr := httptest.NewRecorder()

	controller.DeleteTest(rr, req)

	// Check status code
	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}

	// Check response body
	var response map[string]string
	if err := json.NewDecoder(rr.Body).Decode(&response); err != nil {
		t.Fatalf("could not decode response: %v", err)
	}

	if msg := response["message"]; msg != "Test deleted successfully" {
		t.Errorf("expected message 'Test deleted successfully', got '%s'", msg)
	}
}

// TestDeleteTest_MissingID tests deletion without ID
func TestDeleteTest_MissingID(t *testing.T) {
	mockDAO := &MockTestDAO{}
	service := handlers.NewTestService(mockDAO)
	controller := controllers.NewTestController(service)

	req := createRequestWithHeaders(http.MethodDelete, "/test/delete", nil)
	rr := httptest.NewRecorder()

	controller.DeleteTest(rr, req)

	// Check status code
	if status := rr.Code; status != http.StatusBadRequest {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusBadRequest)
	}
}

// TestListTests_Success tests successful listing of tests
func TestListTests_Success(t *testing.T) {
	mockDAO := &MockTestDAO{
		getAllFunc: func(ctx context.Context) ([]*models.Test, *utils.Exception) {
			return []*models.Test{
				{ID: "test1", Name: "Test 1"},
				{ID: "test2", Name: "Test 2"},
			}, nil
		},
	}

	service := handlers.NewTestService(mockDAO)
	controller := controllers.NewTestController(service)

	req := createRequestWithHeaders(http.MethodGet, "/test/list", nil)
	rr := httptest.NewRecorder()

	controller.ListTests(rr, req)

	// Check status code
	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}

	// Check response body
	var response map[string]interface{}
	if err := json.NewDecoder(rr.Body).Decode(&response); err != nil {
		t.Fatalf("could not decode response: %v", err)
	}

	tests, ok := response["tests"].([]interface{})
	if !ok {
		t.Fatal("expected 'tests' field in response")
	}

	if len(tests) != 2 {
		t.Errorf("expected 2 tests, got %d", len(tests))
	}

	count, ok := response["count"].(float64)
	if !ok {
		t.Fatal("expected 'count' field in response")
	}

	if int(count) != 2 {
		t.Errorf("expected count 2, got %d", int(count))
	}
}

// TestListTests_Empty tests listing when no tests exist
func TestListTests_Empty(t *testing.T) {
	mockDAO := &MockTestDAO{
		getAllFunc: func(ctx context.Context) ([]*models.Test, *utils.Exception) {
			return []*models.Test{}, nil
		},
	}

	service := handlers.NewTestService(mockDAO)
	controller := controllers.NewTestController(service)

	req := createRequestWithHeaders(http.MethodGet, "/test/list", nil)
	rr := httptest.NewRecorder()

	controller.ListTests(rr, req)

	// Check status code
	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}

	var response map[string]interface{}
	json.NewDecoder(rr.Body).Decode(&response)

	count, ok := response["count"].(float64)
	if !ok {
		t.Fatal("expected 'count' field in response")
	}

	if int(count) != 0 {
		t.Errorf("expected count 0, got %d", int(count))
	}
}

// TestListTests_ServiceError tests service error handling
func TestListTests_ServiceError(t *testing.T) {
	mockDAO := &MockTestDAO{
		getAllFunc: func(ctx context.Context) ([]*models.Test, *utils.Exception) {
			return nil, utils.NewException("INTERNAL_SERVER_ERROR", "Database connection failed")
		},
	}

	service := handlers.NewTestService(mockDAO)
	controller := controllers.NewTestController(service)

	req := createRequestWithHeaders(http.MethodGet, "/test/list", nil)
	rr := httptest.NewRecorder()

	controller.ListTests(rr, req)

	// Check status code
	if status := rr.Code; status != http.StatusInternalServerError {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusInternalServerError)
	}

	var errorResponse map[string]string
	json.NewDecoder(rr.Body).Decode(&errorResponse)

	if code := errorResponse["code"]; code != "INTERNAL_SERVER_ERROR" {
		t.Errorf("expected error code 'INTERNAL_SERVER_ERROR', got '%s'", code)
	}
}
