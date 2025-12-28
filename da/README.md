# Data Access (DA) Module

The `da` module contains connectors for external communication, including database connectors and external service API integrations.

## Database Connector Factory Pattern

The database connector uses the Factory Pattern to create different types of database connections while maintaining a consistent interface.

### Components

1. **DBConnector Interface** ([db_connector.go](db_connector.go)) - Defines the contract for all database connectors
2. **DBConfig** ([db_config.go](db_config.go)) - Configuration structure for database connections
3. **PostgresConnector** ([postgres_connector.go](postgres_connector.go)) - PostgreSQL implementation
4. **DBConnectorFactory** ([db_connector_factory.go](db_connector_factory.go)) - Factory for creating connectors

### Usage Example

```go
package main

import (
    "context"
    "fmt"
    "github.com/savinkumarn/go-stencil/da"
    "github.com/savinkumarn/go-stencil/utils"
)

func main() {
    // Create database configuration
    config := da.NewDBConfig(
        "localhost",
        5432,
        "hospitalmgmtdb",
        "zophy",
        "password",
    )

    // Create factory
    factory := da.NewDBConnectorFactory()

    // Create PostgreSQL connector using factory
    connector, err := factory.CreateConnector(da.PostgreSQL, config)
    if err != nil {
        panic(err)
    }

    // Connect to database
    ctx := context.Background()
    if err := connector.Connect(ctx); err != nil {
        panic(err)
    }
    defer connector.Disconnect(ctx)

    // Execute a query
    rows, err := connector.ExecuteQuery(ctx, "SELECT * FROM users WHERE id = $1", 1)
    if err != nil {
        panic(err)
    }
    defer rows.Close()

    // Process results
    for rows.Next() {
        var id int
        var name string
        if err := rows.Scan(&id, &name); err != nil {
            panic(err)
        }
        fmt.Printf("User: %d - %s\n", id, name)
    }
}
```

### Using Transactions

```go
// Begin transaction
tx, err := connector.BeginTransaction(ctx)
if err != nil {
    panic(err)
}

// Execute operations within transaction
_, err = tx.ExecContext(ctx, "INSERT INTO users (name) VALUES ($1)", "John Doe")
if err != nil {
    tx.Rollback()
    panic(err)
}

_, err = tx.ExecContext(ctx, "UPDATE accounts SET balance = balance - 100 WHERE user_id = $1", 1)
if err != nil {
    tx.Rollback()
    panic(err)
}

// Commit transaction
if err := tx.Commit(); err != nil {
    panic(err)
}
```

### Connection Configuration

You can customize the connection pool settings:

```go
config := da.NewDBConfig("localhost", 5432, "mydb", "user", "pass").
    WithSSLMode("require").
    WithConnectionPool(50, 10) // max 50 connections, min 10 idle
```

### Available Methods

#### DBConnector Interface

- `Connect(ctx)` - Establish database connection
- `Disconnect(ctx)` - Close database connection
- `GetDB()` - Get underlying *sql.DB instance
- `Ping(ctx)` - Verify connection is alive
- `ExecuteQuery(ctx, query, args...)` - Execute SELECT queries
- `ExecuteNonQuery(ctx, query, args...)` - Execute INSERT/UPDATE/DELETE
- `BeginTransaction(ctx)` - Start a transaction
- `IsConnected()` - Check connection status

### Error Handling

All methods return custom exceptions following the project's error handling standards:

```go
if err := connector.Connect(ctx); err != nil {
    // err is *utils.Exception with Code and Message
    fmt.Printf("Error Code: %s, Message: %s\n", err.Code, err.Message)
}
```

### PostgreSQL Driver

The PostgreSQL connector uses **pgx** (github.com/jackc/pgx/v5), a high-performance PostgreSQL driver that:
- Provides better performance than lib/pq
- Supports PostgreSQL-specific features
- Has superior connection pooling
- Offers comprehensive PostgreSQL type support
- Uses the standard database/sql interface

### Logging

The PostgreSQL connector automatically logs all operations in JSON format to stdout, including:
- Connection attempts and status
- Query executions
- Errors with stack traces
- Transaction operations

All logs follow the project's logging standards with trace IDs, span IDs, and request IDs when available from context.

### Future Extensions

The factory pattern allows easy addition of new database types:

1. Implement the `DBConnector` interface for the new database
2. Add the new database type to `DBType` constants
3. Update `CreateConnector()` in the factory to return the new implementation
