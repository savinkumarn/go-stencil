package connectors

import (
	"fmt"
)

// DBConfig holds database connection configuration
type DBConfig struct {
	Host     string
	Port     int
	Database string
	User     string
	Password string
	SSLMode  string
	MaxConns int
	MinConns int
}

// NewDBConfig creates a new database configuration with default values
func NewDBConfig(host string, port int, database string, user string, password string) *DBConfig {
	return &DBConfig{
		Host:     host,
		Port:     port,
		Database: database,
		User:     user,
		Password: password,
		SSLMode:  "disable",
		MaxConns: 25,
		MinConns: 5,
	}
}

// GetConnectionString returns the PostgreSQL connection string
func (c *DBConfig) GetConnectionString() string {
	return fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		c.Host, c.Port, c.User, c.Password, c.Database, c.SSLMode,
	)
}

// WithSSLMode sets the SSL mode
func (c *DBConfig) WithSSLMode(sslMode string) *DBConfig {
	c.SSLMode = sslMode
	return c
}

// WithConnectionPool sets the connection pool limits
func (c *DBConfig) WithConnectionPool(maxConns int, minConns int) *DBConfig {
	c.MaxConns = maxConns
	c.MinConns = minConns
	return c
}
