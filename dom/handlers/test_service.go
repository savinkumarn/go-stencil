package handlers

import (
	"context"
	"time"

	domHelpers "github.com/savinkumarn/go-stencil/dom/helpers"
	"github.com/savinkumarn/go-stencil/dom/models"
	"github.com/savinkumarn/go-stencil/utils"
)

// TestDAO interface defines data access operations for Test
type TestDAO interface {
	Create(ctx context.Context, test *models.Test) *utils.Exception
	GetByID(ctx context.Context, id string) (*models.Test, *utils.Exception)
	Update(ctx context.Context, id string, name string) *utils.Exception
	Delete(ctx context.Context, id string) *utils.Exception
	GetAll(ctx context.Context) ([]*models.Test, *utils.Exception)
}

// TestService handles the business logic for test operations
type TestService struct {
	testDAO       TestDAO
	logger        *utils.Logger
	handlerHelper *domHelpers.HandlerHelper
}

// NewTestService creates a new instance of TestService
func NewTestService(testDAO TestDAO) *TestService {
	return &TestService{
		testDAO:       testDAO,
		logger:        utils.NewLogger("test_service.go"),
		handlerHelper: domHelpers.NewHandlerHelper("test_service.go"),
	}
}

// CreateTest creates a new test record
func (s *TestService) CreateTest(ctx context.Context, req *models.CreateTestRequest) (*models.Test, *utils.Exception) {
	var test *models.Test
	var exception *utils.Exception
	startTime := time.Now()

	// Log HANDLER_START
	s.handlerHelper.LogHandlerStart(ctx, "CreateTest handler started")

	// Validate request
	if req.ID == "" {
		exception = utils.NewException("VALIDATION_FAILED", "Test ID is required")
	} else if req.Name == "" {
		exception = utils.NewException("VALIDATION_FAILED", "Test name is required")
	} else {
		// Create test model
		test = &models.Test{
			ID:   req.ID,
			Name: req.Name,
		}

		// Save to database
		err := s.testDAO.Create(ctx, test)
		if err != nil {
			exception = err
			test = nil
		} else {
			markers := utils.NewMarkers().
				Bookmark("TEST_CREATED").
				Data("test_id", test.ID)
			s.logger.InfoWithMarkers(ctx, "Test created successfully", markers)
		}
	}

	// Log HANDLER_END or HANDLER_ERR
	if exception != nil {
		s.handlerHelper.LogHandlerError(ctx, "CreateTest handler failed", startTime, exception)
	} else {
		s.handlerHelper.LogHandlerEnd(ctx, "CreateTest handler completed", startTime)
	}

	return test, exception
}

// GetTest retrieves a test record by ID
func (s *TestService) GetTest(ctx context.Context, id string) (*models.Test, *utils.Exception) {
	var test *models.Test
	var exception *utils.Exception
	startTime := time.Now()

	// Log HANDLER_START
	s.handlerHelper.LogHandlerStart(ctx, "GetTest handler started")

	// Validate request
	if id == "" {
		exception = utils.NewException("VALIDATION_FAILED", "Test ID is required")
	} else {
		// Fetch from database
		var err *utils.Exception
		test, err = s.testDAO.GetByID(ctx, id)
		if err != nil {
			exception = err
		} else {
			markers := utils.NewMarkers().
				Bookmark("TEST_FETCHED").
				Data("test_id", test.ID)
			s.logger.InfoWithMarkers(ctx, "Test fetched successfully", markers)
		}
	}

	// Log HANDLER_END or HANDLER_ERR
	if exception != nil {
		s.handlerHelper.LogHandlerError(ctx, "GetTest handler failed", startTime, exception)
	} else {
		s.handlerHelper.LogHandlerEnd(ctx, "GetTest handler completed", startTime)
	}

	return test, exception
}

// UpdateTest updates an existing test record
func (s *TestService) UpdateTest(ctx context.Context, id string, req *models.UpdateTestRequest) (*models.Test, *utils.Exception) {
	var test *models.Test
	var exception *utils.Exception

	s.logger.Info(ctx, "Processing UpdateTest request")

	// Validate request
	if id == "" {
		exception = utils.NewException("VALIDATION_FAILED", "Test ID is required")
	} else if req.Name == "" {
		exception = utils.NewException("VALIDATION_FAILED", "Test name is required")
	} else {
		// Update in database
		err := s.testDAO.Update(ctx, id, req.Name)
		if err != nil {
			s.logger.Error(ctx, "Failed to update test", err)
			exception = err
		} else {
			// Fetch updated record
			test, err = s.testDAO.GetByID(ctx, id)
			if err != nil {
				s.logger.Error(ctx, "Failed to fetch updated test", err)
				exception = err
			} else {
				markers := utils.NewMarkers().
					Bookmark("TEST_UPDATED").
					Data("test_id", test.ID)
				s.logger.InfoWithMarkers(ctx, "Test updated successfully", markers)
			}
		}
	}

	return test, exception
}

// DeleteTest deletes a test record
func (s *TestService) DeleteTest(ctx context.Context, id string) *utils.Exception {
	var exception *utils.Exception

	s.logger.Info(ctx, "Processing DeleteTest request")

	// Validate request
	if id == "" {
		exception = utils.NewException("VALIDATION_FAILED", "Test ID is required")
	} else {
		// Delete from database
		err := s.testDAO.Delete(ctx, id)
		if err != nil {
			s.logger.Error(ctx, "Failed to delete test", err)
			exception = err
		} else {
			markers := utils.NewMarkers().
				Bookmark("TEST_DELETED").
				Data("test_id", id)
			s.logger.InfoWithMarkers(ctx, "Test deleted successfully", markers)
		}
	}

	return exception
}

// ListTests retrieves all test records
func (s *TestService) ListTests(ctx context.Context) ([]*models.Test, *utils.Exception) {
	var tests []*models.Test
	var exception *utils.Exception

	s.logger.Info(ctx, "Processing ListTests request")

	// Fetch all from database
	tests, err := s.testDAO.GetAll(ctx)
	if err != nil {
		s.logger.Error(ctx, "Failed to list tests", err)
		exception = err
	} else {
		markers := utils.NewMarkers().
			Bookmark("TESTS_LISTED").
			Data("count", len(tests))
		s.logger.InfoWithMarkers(ctx, "Tests listed successfully", markers)
	}

	return tests, exception
}
