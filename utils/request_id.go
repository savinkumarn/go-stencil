package utils

import (
	"github.com/google/uuid"
)

// GenerateRequestID generates a new UUID for request tracking
func GenerateRequestID() string {
	return uuid.New().String()
}