package utils

import (
	"net/http"
	"time"
)

// Log attribute keys
const (
	LogAttrBookmark       = "bookmark"
	LogAttrName           = "name"
	LogAttrHTTPStatus     = "httpstatus"
	LogAttrLatency        = "latency"
	LogAttrDomainErrCode  = "domain_error_code"
	LogAttrAppErrCode     = "app_error_code"
	LogAttrData           = "data"
)

// Markers is a builder for log bookmarks/attributes
type Markers struct {
	markers map[string]interface{}
}

// NewMarkers creates a new Markers instance
func NewMarkers() *Markers {
	return &Markers{
		markers: make(map[string]interface{}),
	}
}

// Bookmark adds a bookmark to the markers
func (m *Markers) Bookmark(bookmark string) *Markers {
	return m.mark(LogAttrBookmark, bookmark)
}

// Name adds a name to the markers
func (m *Markers) Name(name string) *Markers {
	return m.mark(LogAttrName, name)
}

// HTTPStatus adds HTTP status code to the markers
func (m *Markers) HTTPStatus(statusCode int) *Markers {
	return m.mark(LogAttrHTTPStatus, statusCode)
}

// Latency calculates and adds latency in milliseconds
func (m *Markers) Latency(startTime int64) *Markers {
	if startTime > 0 {
		latency := time.Now().UnixMilli() - startTime
		return m.mark(LogAttrLatency, latency)
	}
	return m.mark(LogAttrLatency, "UNKNOWN")
}

// Error adds error code information
func (m *Markers) Error(err *Exception) *Markers {
	if err != nil {
		m.mark(LogAttrAppErrCode, err.Code)
	}
	return m
}

// DomainError adds domain-specific error code
func (m *Markers) DomainError(code string) *Markers {
	return m.mark(LogAttrDomainErrCode, code)
}

// Data adds arbitrary data to markers
func (m *Markers) Data(key string, value interface{}) *Markers {
	return m.mark(key, value)
}

// Build returns the markers map
func (m *Markers) Build() map[string]interface{} {
	if m.markers == nil {
		return make(map[string]interface{})
	}
	return m.markers
}

// HTTPStatusFromCode converts HTTP status code to status text
func HTTPStatusFromCode(code int) string {
	return http.StatusText(code)
}

// mark is a private helper to add key-value pairs
func (m *Markers) mark(key string, value interface{}) *Markers {
	if m.markers == nil {
		m.markers = make(map[string]interface{})
	}
	m.markers[key] = value
	return m
}