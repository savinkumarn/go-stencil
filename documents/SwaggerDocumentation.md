# Swagger API Documentation

This project includes comprehensive OpenAPI 3.0 (Swagger) documentation for all REST APIs.

## Files

- **`swagger.yaml`** - OpenAPI 3.0 specification in YAML format
- **`swagger-ui.html`** - Interactive Swagger UI for testing APIs

## Viewing the Documentation

### Option 1: Using Swagger UI (Recommended)

1. Start the Go-Stencil server:
   ```bash
   go run main.go
   ```

2. Open `swagger-ui.html` in your web browser:
   - **Windows**: Double-click the file or open with your browser
   - **Mac/Linux**: `open swagger-ui.html` or `xdg-open swagger-ui.html`

3. The Swagger UI will load and display all available endpoints with:
   - Request/response schemas
   - Required headers
   - Example requests
   - Try-it-out functionality

### Option 2: Using Swagger Editor Online

1. Go to [https://editor.swagger.io/](https://editor.swagger.io/)
2. Click **File** → **Import file**
3. Select `swagger.yaml`
4. View and edit the API documentation

### Option 3: Using VS Code Extension

1. Install the **Swagger Viewer** extension in VS Code
2. Open `swagger.yaml`
3. Press `Shift + Alt + P` (Windows/Linux) or `Shift + Option + P` (Mac)
4. Select **Preview Swagger**

## API Testing with Swagger UI

The Swagger UI allows you to test APIs directly from the browser:

1. Click on any endpoint to expand it
2. Click **Try it out** button
3. Fill in the required headers:
   - `x-b3-traceid`: e.g., `trace123`
   - `x-b3-spanid`: e.g., `span456`
   - `user-id`: e.g., `user789`
4. Fill in request parameters/body
5. Click **Execute**
6. View the response

## Available Endpoints

### Hello World
- **GET** `/hello` - Returns a simple hello message

### Test CRUD Operations
- **POST** `/test/create` - Create a new test
- **GET** `/test/get?id={id}` - Get test by ID
- **PUT** `/test/update?id={id}` - Update test
- **DELETE** `/test/delete?id={id}` - Delete test
- **GET** `/test/list` - List all tests

## Required Headers

All endpoints require these headers:
- `x-b3-traceid` - Alphanumeric trace ID for distributed tracing
- `x-b3-spanid` - Alphanumeric span ID for distributed tracing
- `user-id` - Alphanumeric user identifier

## Response Headers

All successful responses include:
- `x-b3-traceid` - Echo of request trace ID
- `x-b3-spanid` - Echo of request span ID
- `user-id` - Echo of request user ID
- `x-request-id` - Generated unique request ID (UUID)

## Error Codes

The API uses custom error codes in ALL_CAPS format:

| Code | HTTP Status | Description |
|------|-------------|-------------|
| `VALIDATION_FAILED` | 400 | Request validation failed |
| `BAD_REQUEST` | 400 | Invalid request format |
| `NOT_FOUND` | 404 | Resource not found |
| `MISSING_HEADER` | 400 | Required header missing |
| `INVALID_HEADER` | 400 | Header format invalid |
| `INTERNAL_SERVER_ERROR` | 500 | Internal server error |
| `DB_CONNECTION_FAILED` | 500 | Database connection failed |
| `DB_NOT_CONNECTED` | 500 | Database not connected |
| `QUERY_EXECUTION_FAILED` | 500 | Query execution failed |

## Generating Client SDKs

You can generate client SDKs in various languages using the Swagger specification:

### Using Swagger Codegen

```bash
# Install swagger-codegen
npm install -g @openapitools/openapi-generator-cli

# Generate JavaScript client
openapi-generator-cli generate -i swagger.yaml -g javascript -o ./client/javascript

# Generate Python client
openapi-generator-cli generate -i swagger.yaml -g python -o ./client/python

# Generate Java client
openapi-generator-cli generate -i swagger.yaml -g java -o ./client/java
```

### Using Online Generator

1. Go to [https://generator.swagger.io/](https://generator.swagger.io/)
2. Upload `swagger.yaml`
3. Select your target language/framework
4. Download the generated client SDK

## Integration with API Tools

### Postman

1. Open Postman
2. Click **Import**
3. Select `swagger.yaml`
4. All endpoints will be imported as a collection

### Insomnia

1. Open Insomnia
2. Click **Create** → **Import From File**
3. Select `swagger.yaml`
4. Endpoints imported and ready to use

### cURL

The Swagger spec includes example cURL commands for each endpoint. View them in Swagger UI under each operation.

## Updating the Documentation

When adding new endpoints or modifying existing ones:

1. Update `swagger.yaml` with the new endpoint specifications
2. Follow the existing patterns for consistency
3. Include all required headers, parameters, and response schemas
4. Add example values for clarity
5. Test the updated spec in Swagger UI

## Validation

Validate the Swagger specification:

```bash
# Using swagger-cli
npm install -g @apidevtools/swagger-cli
swagger-cli validate swagger.yaml

# Using online validator
# Visit: https://validator.swagger.io/
# Paste the URL or content of swagger.yaml
```

## Best Practices

1. **Keep it updated** - Update Swagger docs when APIs change
2. **Use examples** - Provide realistic example values
3. **Document errors** - Include all possible error responses
4. **Version APIs** - Use versioning in your API paths when needed
5. **Add descriptions** - Write clear descriptions for all operations

## Additional Resources

- [OpenAPI Specification](https://swagger.io/specification/)
- [Swagger Editor](https://editor.swagger.io/)
- [Swagger UI Documentation](https://swagger.io/tools/swagger-ui/)
- [OpenAPI Generator](https://openapi-generator.tech/)
