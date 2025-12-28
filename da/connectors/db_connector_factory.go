package connectors

import (
	"github.com/savinkumarn/go-stencil/utils"
)

// DBType represents the type of database
type DBType string

const (
	PostgreSQL DBType = "POSTGRESQL"
	MySQL      DBType = "MYSQL"
	SQLite     DBType = "SQLITE"
)

// DBConnectorFactory creates database connectors based on type
type DBConnectorFactory struct{}

// NewDBConnectorFactory creates a new factory instance
func NewDBConnectorFactory() *DBConnectorFactory {
	return &DBConnectorFactory{}
}

// CreateConnector creates a database connector based on the specified type
func (f *DBConnectorFactory) CreateConnector(dbType DBType, config *DBConfig) (DBConnector, *utils.Exception) {
	switch dbType {
	case PostgreSQL:
		return NewPostgresConnector(config), nil
	case MySQL:
		return nil, utils.NewException("DB_TYPE_NOT_IMPLEMENTED", "MySQL connector not yet implemented")
	case SQLite:
		return nil, utils.NewException("DB_TYPE_NOT_IMPLEMENTED", "SQLite connector not yet implemented")
	default:
		return nil, utils.NewException("INVALID_DB_TYPE", "Invalid or unsupported database type")
	}
}
