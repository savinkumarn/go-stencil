package connectors

import (
	"context"
	"database/sql"

	"github.com/savinkumarn/go-stencil/utils"
)

// DBConnector defines the interface for database connectors
type DBConnector interface {
	// Connect establishes connection to the database
	Connect(ctx context.Context) *utils.Exception

	// Disconnect closes the database connection
	Disconnect(ctx context.Context) *utils.Exception

	// GetDB returns the underlying sql.DB instance for executing queries
	GetDB() *sql.DB

	// Ping verifies the connection to the database
	Ping(ctx context.Context) *utils.Exception

	// ExecuteQuery executes a SELECT query and returns rows
	ExecuteQuery(ctx context.Context, query string, args ...interface{}) (*sql.Rows, *utils.Exception)

	// ExecuteNonQuery executes INSERT, UPDATE, DELETE queries
	ExecuteNonQuery(ctx context.Context, query string, args ...interface{}) (sql.Result, *utils.Exception)

	// BeginTransaction starts a database transaction
	BeginTransaction(ctx context.Context) (*sql.Tx, *utils.Exception)

	// IsConnected checks if the database connection is active
	IsConnected() bool
}
