# Go-Stencil

A skeleton framework for building REST API servers in Go with a clean, modular architecture.

## Project Structure

```
go-stencil/
├── app/              # Routers, controllers, and helpers
├── dom/              # Handlers and services (business logic)
├── da/               # Data access connectors
├── utils/            # Utilities (context, logs, exceptions)
├── main.go           # Application entry point
├── CODING_STANDARDS.md
└── README.md
```

## Module Architecture

- **app**: HTTP routing and controllers
- **dom**: Business logic and domain services
- **da**: Database and external service connectors
- **utils**: Cross-cutting utilities and exception handling

## Getting Started

### Prerequisites
- Go 1.x or higher

### Running the Application

```bash
cd go-stencil
go run main.go
```

The server will start on port **6789**.

### Testing the Hello World Endpoint

```bash
curl http://localhost:6789/hello
```

**Response:**
```json
{
  "message": "Hello World"
}
```

## Exception Handling

All exceptions use a custom Exception structure with:
- `code`: Error code in ALL_CAPS (e.g., "INTERNAL_SERVER_ERROR")
- `message`: Human-readable error message

Example error response:
```json
{
  "code": "VALIDATION_FAILED",
  "message": "Invalid input provided"
}
```

## Development

For detailed coding standards and guidelines, see [CODING_STANDARDS.md](CODING_STANDARDS.md).

## License

This is a skeleton framework for personal projects.
