package constants

// Dom module logging bookmarks
// These constants are used exclusively within the dom module and should never be cross-used
const (
	// HANDLER_START - Bookmark logged at the entry of a handler/service method
	// Log level: INFO
	// Context: At the beginning of business logic execution
	HANDLER_START = "HANDLER_START"

	// HANDLER_END - Bookmark logged at the successful completion of a handler/service method
	// Log level: INFO
	// Context: At the end of successful business logic execution, includes latency
	HANDLER_END = "HANDLER_END"

	// HANDLER_ERR - Bookmark logged when handler/service encounters an error
	// Log level: ERROR
	// Context: When business logic fails or exception occurs, includes latency and error details
	HANDLER_ERR = "HANDLER_ERR"
)
