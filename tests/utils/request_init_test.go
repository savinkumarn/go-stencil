package utils_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/savinkumarn/go-stencil/utils"
)

func TestInitializeRequest_Success(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("x-b3-traceid", "trace123")
	req.Header.Set("x-b3-spanid", "span456")
	req.Header.Set("user-id", "user789")

	ctx, err := utils.InitializeRequest(req, "TEST_API")

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if ctx == nil {
		t.Fatal("expected context to be created")
	}

	// Verify context values
	if traceID := utils.GetTraceID(ctx); traceID != "trace123" {
		t.Errorf("expected traceID 'trace123', got '%s'", traceID)
	}

	if spanID := utils.GetSpanID(ctx); spanID != "span456" {
		t.Errorf("expected spanID 'span456', got '%s'", spanID)
	}

	if userID := utils.GetUserID(ctx); userID != "user789" {
		t.Errorf("expected userID 'user789', got '%s'", userID)
	}

	if trigger := utils.GetTrigger(ctx); trigger != "TEST_API" {
		t.Errorf("expected trigger 'TEST_API', got '%s'", trigger)
	}

	requestID := utils.GetRequestID(ctx)
	if requestID == "" {
		t.Error("expected requestID to be generated")
	}

	startTime := utils.GetStartTime(ctx)
	if startTime == 0 {
		t.Error("expected startTime to be set")
	}
}

func TestInitializeRequest_MissingTraceID(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("x-b3-spanid", "span456")
	req.Header.Set("user-id", "user789")

	ctx, err := utils.InitializeRequest(req, "TEST_API")

	if err == nil {
		t.Fatal("expected error for missing trace ID")
	}

	if ctx != nil {
		t.Error("expected context to be nil on error")
	}

	if err.Code != utils.MISSING_HEADER {
		t.Errorf("expected error code '%s', got '%s'", utils.MISSING_HEADER, err.Code)
	}
}

func TestInitializeRequest_MissingSpanID(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("x-b3-traceid", "trace123")
	req.Header.Set("user-id", "user789")

	_, err := utils.InitializeRequest(req, "TEST_API")

	if err == nil {
		t.Fatal("expected error for missing span ID")
	}

	if err.Code != utils.MISSING_HEADER {
		t.Errorf("expected error code '%s', got '%s'", utils.MISSING_HEADER, err.Code)
	}
}

func TestInitializeRequest_MissingUserID(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("x-b3-traceid", "trace123")
	req.Header.Set("x-b3-spanid", "span456")

	_, err := utils.InitializeRequest(req, "TEST_API")

	if err == nil {
		t.Fatal("expected error for missing user ID")
	}

	if err.Code != utils.MISSING_HEADER {
		t.Errorf("expected error code '%s', got '%s'", utils.MISSING_HEADER, err.Code)
	}
}

func TestInitializeRequest_InvalidTraceIDFormat(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("x-b3-traceid", "trace-123")
	req.Header.Set("x-b3-spanid", "span456")
	req.Header.Set("user-id", "user789")

	_, err := utils.InitializeRequest(req, "TEST_API")

	if err == nil {
		t.Fatal("expected error for invalid trace ID format")
	}

	if err.Code != utils.INVALID_HEADER {
		t.Errorf("expected error code '%s', got '%s'", utils.INVALID_HEADER, err.Code)
	}
}

func TestInitializeRequest_InvalidSpanIDFormat(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("x-b3-traceid", "trace123")
	req.Header.Set("x-b3-spanid", "span@456")
	req.Header.Set("user-id", "user789")

	_, err := utils.InitializeRequest(req, "TEST_API")

	if err == nil {
		t.Fatal("expected error for invalid span ID format")
	}

	if err.Code != utils.INVALID_HEADER {
		t.Errorf("expected error code '%s', got '%s'", utils.INVALID_HEADER, err.Code)
	}
}

func TestInitializeRequest_InvalidUserIDFormat(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("x-b3-traceid", "trace123")
	req.Header.Set("x-b3-spanid", "span456")
	req.Header.Set("user-id", "user_789")

	_, err := utils.InitializeRequest(req, "TEST_API")

	if err == nil {
		t.Fatal("expected error for invalid user ID format")
	}

	if err.Code != utils.INVALID_HEADER {
		t.Errorf("expected error code '%s', got '%s'", utils.INVALID_HEADER, err.Code)
	}
}
