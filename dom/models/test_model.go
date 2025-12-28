package models

// Test represents the Test table model
type Test struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// CreateTestRequest represents the request body for creating a test
type CreateTestRequest struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// UpdateTestRequest represents the request body for updating a test
type UpdateTestRequest struct {
	Name string `json:"name"`
}
