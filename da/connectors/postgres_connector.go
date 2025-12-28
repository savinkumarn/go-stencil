package connectors

import (
	"context"
	"database/sql"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/savinkumarn/go-stencil/da/constants"
	"github.com/savinkumarn/go-stencil/utils"
)

// PostgresConnector implements DBConnector for PostgreSQL
type PostgresConnector struct {
	config    *DBConfig
	db        *sql.DB
	logger    *utils.Logger
	connected bool
}

// NewPostgresConnector creates a new PostgreSQL connector instance
func NewPostgresConnector(config *DBConfig) *PostgresConnector {
	return &PostgresConnector{
		config:    config,
		logger:    utils.NewLogger("postgres_connector.go"),
		connected: false,
	}
}

// Connect establishes connection to the PostgreSQL database
func (p *PostgresConnector) Connect(ctx context.Context) *utils.Exception {
	var exception *utils.Exception

	p.logger.Info(ctx, "Attempting to connect to PostgreSQL database")

	connStr := p.config.GetConnectionString()
	db, err := sql.Open("pgx", connStr)
	if err != nil {
		p.logger.Error(ctx, "Failed to open database connection", utils.Wrap(err, "DB_CONNECTION_FAILED"))
		exception = utils.Wrap(err, "DB_CONNECTION_FAILED")
	} else {
		// Set connection pool settings
		db.SetMaxOpenConns(p.config.MaxConns)
		db.SetMaxIdleConns(p.config.MinConns)

		// Verify connection
		if pingErr := db.PingContext(ctx); pingErr != nil {
			p.logger.Error(ctx, "Failed to ping database", utils.Wrap(pingErr, "DB_PING_FAILED"))
			db.Close()
			exception = utils.Wrap(pingErr, "DB_PING_FAILED")
		} else {
			p.db = db
			p.connected = true

			markers := utils.NewMarkers().Bookmark(constants.DATABASE_CONNECTION_SUCCESSFUL)
			info := map[string]interface{}{
				"database": p.config.Database,
				"host":     p.config.Host,
			}
			p.logger.InfoWithData(ctx, "Successfully connected to PostgreSQL database", markers, info)
		}
	}

	return exception
}

// Disconnect closes the database connection
func (p *PostgresConnector) Disconnect(ctx context.Context) *utils.Exception {
	var exception *utils.Exception

	if !p.connected || p.db == nil {
		p.logger.Warn(ctx, "Database connection already closed or not initialized")
	} else {
		p.logger.Info(ctx, "Closing database connection")

		if err := p.db.Close(); err != nil {
			p.logger.Error(ctx, "Failed to close database connection", utils.Wrap(err, "DB_CLOSE_FAILED"))
			exception = utils.Wrap(err, "DB_CLOSE_FAILED")
		} else {
			p.connected = false
			p.logger.Info(ctx, "Database connection closed successfully")
		}
	}

	return exception
}

// GetDB returns the underlying sql.DB instance
func (p *PostgresConnector) GetDB() *sql.DB {
	return p.db
}

// Ping verifies the connection to the database
func (p *PostgresConnector) Ping(ctx context.Context) *utils.Exception {
	var exception *utils.Exception

	if !p.connected || p.db == nil {
		exception = utils.NewException("DB_NOT_CONNECTED", "Database connection is not established")
	} else {
		if err := p.db.PingContext(ctx); err != nil {
			p.connected = false
			p.logger.Error(ctx, "Database ping failed", utils.Wrap(err, "DB_PING_FAILED"))
			exception = utils.Wrap(err, "DB_PING_FAILED")
		}
	}

	return exception
}

// ExecuteQuery executes a SELECT query and returns rows
func (p *PostgresConnector) ExecuteQuery(ctx context.Context, query string, args ...interface{}) (*sql.Rows, *utils.Exception) {
	var rows *sql.Rows
	var exception *utils.Exception

	if !p.connected || p.db == nil {
		exception = utils.NewException("DB_NOT_CONNECTED", "Database connection is not established")
	} else {
		markers := utils.NewMarkers().Bookmark(constants.DATABASE_QUERY_START)
		info := map[string]interface{}{"query": query}
		p.logger.InfoWithData(ctx, "Executing query", markers, info)

		var err error
		rows, err = p.db.QueryContext(ctx, query, args...)
		if err != nil {
			failMarkers := utils.NewMarkers().Bookmark(constants.DATABASE_QUERY_FAILED)
			p.logger.ErrorWithMarkers(ctx, "Query execution failed", failMarkers, utils.Wrap(err, "QUERY_EXECUTION_FAILED"))
			exception = utils.Wrap(err, "QUERY_EXECUTION_FAILED")
		}
	}

	return rows, exception
}

// ExecuteNonQuery executes INSERT, UPDATE, DELETE queries
func (p *PostgresConnector) ExecuteNonQuery(ctx context.Context, query string, args ...interface{}) (sql.Result, *utils.Exception) {
	var result sql.Result
	var exception *utils.Exception

	if !p.connected || p.db == nil {
		exception = utils.NewException("DB_NOT_CONNECTED", "Database connection is not established")
	} else {
		markers := utils.NewMarkers().Bookmark(constants.DATABASE_QUERY_START)
		info := map[string]interface{}{"query": query}
		p.logger.InfoWithData(ctx, "Executing non-query statement", markers, info)

		var err error
		result, err = p.db.ExecContext(ctx, query, args...)
		if err != nil {
			failMarkers := utils.NewMarkers().Bookmark(constants.DATABASE_QUERY_FAILED)
			p.logger.ErrorWithMarkers(ctx, "Non-query execution failed", failMarkers, utils.Wrap(err, "QUERY_EXECUTION_FAILED"))
			exception = utils.Wrap(err, "QUERY_EXECUTION_FAILED")
		}
	}

	return result, exception
}

// BeginTransaction starts a database transaction
func (p *PostgresConnector) BeginTransaction(ctx context.Context) (*sql.Tx, *utils.Exception) {
	var tx *sql.Tx
	var exception *utils.Exception

	if !p.connected || p.db == nil {
		exception = utils.NewException("DB_NOT_CONNECTED", "Database connection is not established")
	} else {
		p.logger.Info(ctx, "Starting database transaction")

		var err error
		tx, err = p.db.BeginTx(ctx, nil)
		if err != nil {
			p.logger.Error(ctx, "Failed to start transaction", utils.Wrap(err, "TRANSACTION_BEGIN_FAILED"))
			exception = utils.Wrap(err, "TRANSACTION_BEGIN_FAILED")
		}
	}

	return tx, exception
}

// IsConnected checks if the database connection is active
func (p *PostgresConnector) IsConnected() bool {
	return p.connected && p.db != nil
}
