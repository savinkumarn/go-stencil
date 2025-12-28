package dom_test

import (
	"context"
	"testing"

	"github.com/savinkumarn/go-stencil/dom/constants"
	"github.com/savinkumarn/go-stencil/dom/handlers"
	"github.com/savinkumarn/go-stencil/dom/models"
	"github.com/savinkumarn/go-stencil/utils"
)

// MockTestDAO implements the TestDAO interface for testing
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

// Helper function to create test context
func createTestContext() context.Context {
	ctx, _ := utils.NewRequestContext("trace123", "span456", "user789", "req-id-123", constants.CREATE_TEST_API, 0)
	return ctx
}

// TestCreateTest_Success tests successful test creation
func TestCreateTest_Success(t *testing.T) {
	mockDAO := &MockTestDAO{
		createFunc: func(ctx context.Context, test *models.Test) *utils.Exception {
			// Simulate successful database insert
			return nil
		},
	}

	service := handlers.NewTestService(mockDAO)
	ctx := createTestContext()

	req := &models.CreateTestRequest{
		ID:   "test123",
		Name: "Test Item",
	}

	test, err := service.CreateTest(ctx, req)

	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}

	if test == nil {
		t.Fatal("expected test to be created, got nil")
	}

	if test.ID != "test123" {
		t.Errorf("expected test ID 'test123', got '%s'", test.ID)
	}

	if test.Name != "Test Item" {
		t.Errorf("expected test name 'Test Item', got '%s'", test.Name)
	}
}

// TestCreateTest_MissingID tests validation for missing ID
func TestCreateTest_MissingID(t *testing.T) {
	mockDAO := &MockTestDAO{}
	service := handlers.NewTestService(mockDAO)
	ctx := createTestContext()

	req := &models.CreateTestRequest{
		ID:   "",
		Name: "Test Item",
	}

	test, err := service.CreateTest(ctx, req)

	if err == nil {
		t.Error("expected validation error, got nil")
	}

	if test != nil {
		t.Error("expected test to be nil on validation error")
	}

	if err.Code != "VALIDATION_FAILED" {
		t.Errorf("expected error code 'VALIDATION_FAILED', got '%s'", err.Code)
	}

	if err.StackTrace == "" {
		t.Error("expected stack trace to be captured in exception")
	}
}

// TestCreateTest_MissingName tests validation for missing name
func TestCreateTest_MissingName(t *testing.T) {
	mockDAO := &MockTestDAO{}
	service := handlers.NewTestService(mockDAO)
	ctx := createTestContext()

	req := &models.CreateTestRequest{
		ID:   "test123",
		Name: "",
	}

	test, err := service.CreateTest(ctx, req)

	if err == nil {
		t.Error("expected validation error, got nil")
	}

	if test != nil {
		t.Error("expected test to be nil on validation error")
	}

	if err.Code != "VALIDATION_FAILED" {
		t.Errorf("expected error code 'VALIDATION_FAILED', got '%s'", err.Code)
	}
}

// TestCreateTest_DatabaseError tests database error handling
func TestCreateTest_DatabaseError(t *testing.T) {
	mockDAO := &MockTestDAO{
		createFunc: func(ctx context.Context, test *models.Test) *utils.Exception {
			// Simulate database error
			return utils.NewException("INTERNAL_SERVER_ERROR", "Database connection failed")
		},
	}

	service := handlers.NewTestService(mockDAO)
	ctx := createTestContext()

	req := &models.CreateTestRequest{
		ID:   "test123",
		Name: "Test Item",
	}

	test, err := service.CreateTest(ctx, req)

	if err == nil {
		t.Error("expected database error, got nil")
	}

	if test != nil {
		t.Error("expected test to be nil on database error")
	}

	if err.Code != "INTERNAL_SERVER_ERROR" {
		t.Errorf("expected error code 'INTERNAL_SERVER_ERROR', got '%s'", err.Code)
	}

	if err.StackTrace == "" {
		t.Error("expected stack trace to be captured in exception")
	}
}

// TestGetTest_Success tests successful test retrieval
func TestGetTest_Success(t *testing.T) {
	mockDAO := &MockTestDAO{
		getByIDFunc: func(ctx context.Context, id string) (*models.Test, *utils.Exception) {
			return &models.Test{
				ID:   id,
				Name: "Retrieved Test",
			}, nil
		},
	}

	service := handlers.NewTestService(mockDAO)
	ctx := createTestContext()

	test, err := service.GetTest(ctx, "test123")

	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}

	if test == nil {
		t.Fatal("expected test to be retrieved, got nil")
	}

	if test.ID != "test123" {
		t.Errorf("expected test ID 'test123', got '%s'", test.ID)
	}

	if test.Name != "Retrieved Test" {
		t.Errorf("expected test name 'Retrieved Test', got '%s'", test.Name)
	}
}

// TestGetTest_MissingID tests validation for missing ID
func TestGetTest_MissingID(t *testing.T) {
	mockDAO := &MockTestDAO{}
	service := handlers.NewTestService(mockDAO)
	ctx := createTestContext()

	test, err := service.GetTest(ctx, "")

	if err == nil {
		t.Error("expected validation error, got nil")
	}

	if test != nil {
		t.Error("expected test to be nil on validation error")
	}

	if err.Code != "VALIDATION_FAILED" {
		t.Errorf("expected error code 'VALIDATION_FAILED', got '%s'", err.Code)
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
	ctx := createTestContext()

	test, err := service.GetTest(ctx, "nonexistent")

	if err == nil {
		t.Error("expected not found error, got nil")
	}

	if test != nil {
		t.Error("expected test to be nil when not found")
	}

	if err.Code != "NOT_FOUND" {
		t.Errorf("expected error code 'NOT_FOUND', got '%s'", err.Code)
	}
}

// TestUpdateTest_Success tests successful test update
func TestUpdateTest_Success(t *testing.T) {
	mockDAO := &MockTestDAO{
		updateFunc: func(ctx context.Context, id string, name string) *utils.Exception {
			return nil
		},
		getByIDFunc: func(ctx context.Context, id string) (*models.Test, *utils.Exception) {
			return &models.Test{
				ID:   id,
				Name: "Updated Test",
			}, nil
		},
	}

	service := handlers.NewTestService(mockDAO)
	ctx := createTestContext()

	req := &models.UpdateTestRequest{
		Name: "Updated Test",
	}

	test, err := service.UpdateTest(ctx, "test123", req)

	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}

	if test == nil {
		t.Fatal("expected test to be returned, got nil")
	}

	if test.Name != "Updated Test" {
		t.Errorf("expected test name 'Updated Test', got '%s'", test.Name)
	}
}

// TestUpdateTest_MissingID tests validation for missing ID
func TestUpdateTest_MissingID(t *testing.T) {
	mockDAO := &MockTestDAO{}
	service := handlers.NewTestService(mockDAO)
	ctx := createTestContext()

	req := &models.UpdateTestRequest{
		Name: "Updated Test",
	}

	test, err := service.UpdateTest(ctx, "", req)

	if err == nil {
		t.Error("expected validation error, got nil")
	}

	if test != nil {
		t.Error("expected test to be nil on validation error")
	}

	if err.Code != "VALIDATION_FAILED" {
		t.Errorf("expected error code 'VALIDATION_FAILED', got '%s'", err.Code)
	}
}

// TestUpdateTest_MissingName tests validation for missing name
func TestUpdateTest_MissingName(t *testing.T) {
	mockDAO := &MockTestDAO{}
	service := handlers.NewTestService(mockDAO)
	ctx := createTestContext()

	req := &models.UpdateTestRequest{
		Name: "",
	}

	test, err := service.UpdateTest(ctx, "test123", req)

	if err == nil {
		t.Error("expected validation error, got nil")
	}

	if test != nil {
		t.Error("expected test to be nil on validation error")
	}

	if err.Code != "VALIDATION_FAILED" {
		t.Errorf("expected error code 'VALIDATION_FAILED', got '%s'", err.Code)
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
	ctx := createTestContext()

	err := service.DeleteTest(ctx, "test123")

	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}
}

// TestDeleteTest_MissingID tests validation for missing ID
func TestDeleteTest_MissingID(t *testing.T) {
	mockDAO := &MockTestDAO{}
	service := handlers.NewTestService(mockDAO)
	ctx := createTestContext()

	err := service.DeleteTest(ctx, "")

	if err == nil {
		t.Error("expected validation error, got nil")
	}

	if err.Code != "VALIDATION_FAILED" {
		t.Errorf("expected error code 'VALIDATION_FAILED', got '%s'", err.Code)
	}
}

// TestDeleteTest_DatabaseError tests database error handling
func TestDeleteTest_DatabaseError(t *testing.T) {
	mockDAO := &MockTestDAO{
		deleteFunc: func(ctx context.Context, id string) *utils.Exception {
			return utils.NewException("INTERNAL_SERVER_ERROR", "Database connection failed")
		},
	}

	service := handlers.NewTestService(mockDAO)
	ctx := createTestContext()

	err := service.DeleteTest(ctx, "test123")

	if err == nil {
		t.Error("expected database error, got nil")
	}

	if err.Code != "INTERNAL_SERVER_ERROR" {
		t.Errorf("expected error code 'INTERNAL_SERVER_ERROR', got '%s'", err.Code)
	}
}

// TestListTests_Success tests successful retrieval of all tests
func TestListTests_Success(t *testing.T) {
	mockDAO := &MockTestDAO{
		getAllFunc: func(ctx context.Context) ([]*models.Test, *utils.Exception) {
			return []*models.Test{
				{ID: "test1", Name: "Test 1"},
				{ID: "test2", Name: "Test 2"},
				{ID: "test3", Name: "Test 3"},
			}, nil
		},
	}

	service := handlers.NewTestService(mockDAO)
	ctx := createTestContext()

	tests, err := service.ListTests(ctx)

	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}

	if tests == nil {
		t.Fatal("expected tests to be returned, got nil")
	}

	if len(tests) != 3 {
		t.Errorf("expected 3 tests, got %d", len(tests))
	}
}

// TestListTests_Empty tests retrieval when no tests exist
func TestListTests_Empty(t *testing.T) {
	mockDAO := &MockTestDAO{
		getAllFunc: func(ctx context.Context) ([]*models.Test, *utils.Exception) {
			return []*models.Test{}, nil
		},
	}

	service := handlers.NewTestService(mockDAO)
	ctx := createTestContext()

	tests, err := service.ListTests(ctx)

	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}

	if tests == nil {
		t.Fatal("expected empty array, got nil")
	}

	if len(tests) != 0 {
		t.Errorf("expected 0 tests, got %d", len(tests))
	}
}

// TestListTests_DatabaseError tests database error handling
func TestListTests_DatabaseError(t *testing.T) {
	mockDAO := &MockTestDAO{
		getAllFunc: func(ctx context.Context) ([]*models.Test, *utils.Exception) {
			return nil, utils.NewException("INTERNAL_SERVER_ERROR", "Database connection failed")
		},
	}

	service := handlers.NewTestService(mockDAO)
	ctx := createTestContext()

	tests, err := service.ListTests(ctx)

	if err == nil {
		t.Error("expected database error, got nil")
	}

	if tests != nil {
		t.Error("expected tests to be nil on error")
	}

	if err.Code != "INTERNAL_SERVER_ERROR" {
		t.Errorf("expected error code 'INTERNAL_SERVER_ERROR', got '%s'", err.Code)
	}
}
