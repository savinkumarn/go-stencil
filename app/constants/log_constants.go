package constants

// App module logging bookmarks
// These constants are used exclusively within the app module and should never be cross-used
const (
	// REQUEST_START - Bookmark logged at the start of request processing after request initialization
	// Log level: INFO
	// Context: After headers are validated and context is created
	REQUEST_START = "REQUEST_START"

	// REQUEST_SUCCESS - Bookmark logged upon successful completion of request
	// Log level: INFO
	// Context: After successful response is sent, includes latency and HTTP status code
	REQUEST_SUCCESS = "REQUEST_SUCCESS"

	// REQUEST_ERR - Bookmark logged when request processing fails
	// Log level: ERROR
	// Context: When exception occurs or error response is sent, includes status code and error details
	REQUEST_ERR = "REQUEST_ERR"
)