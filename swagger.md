# Agora Restaurant Management API - Swagger Documentation

## Overview

This API provides comprehensive documentation for the Agora Restaurant Management system. The documentation is auto-generated from code comments using Swaggo.

## Accessing Swagger UI

### Local Development
1. Start the server: `go run ./cmd/server`
2. Open browser to: `http://localhost:3000/swagger/`
3. The interactive Swagger UI will load, showing all available endpoints

### Production
- Replace `localhost:3000` with your production server URL
- Ensure the `/swagger/` route is accessible

## API Documentation JSON

### Getting the JSON File
The API documentation is available in JSON format for import into tools like Postman:

```bash
# Get the Swagger JSON file
curl -o swagger.json http://localhost:3000/swagger/doc.json

# Or view it in browser
open http://localhost:3000/swagger/doc.json
```

### Importing to Postman
1. Open Postman
2. Click "Import" in the top left
3. Select "File" tab
4. Choose the downloaded `swagger.json` file
5. Click "Import"

This will create a new collection with all API endpoints, including:
- Request methods (GET, POST, PUT, DELETE)
- Request bodies with example schemas
- Response schemas
- Authentication requirements (if any)

## API Base URL

All API endpoints are prefixed with `/api/v1`:

- Base URL: `http://localhost:3000/api/v1`
- Health Check: `http://localhost:3000/health`

## Key Endpoints

### Menu Items Management
- `GET /menu-items` - List all menu items with filtering
- `POST /menu-items` - Create new menu item
- `GET /menu-items/{id}` - Get specific menu item
- `PUT /menu-items/{id}` - Update menu item
- `DELETE /menu-items/{id}` - Delete menu item
- `POST /menu-items/{id}/restore` - Restore deleted item

### Health Checks
- `GET /health` - Basic health check
- `GET /health/db` - Comprehensive health check with database status

### Security
- All endpoints except `/health` require `X-API-Key` header
- Production-grade security headers enabled
- Input sanitization for XSS prevention

## Request/Response Format

### Request Body Example
```json
{
  "name": "Margherita Pizza",
  "description": "Classic tomato and mozzarella pizza",
  "price": "15.99",
  "category": "main",
  "is_available": true
}
```

### Response Format
```json
{
  "data": { ... },
  "message": "Operation successful"
}
```

### Error Response Format
```json
{
  "code": 400,
  "error": "Bad Request",
  "message": "Validation failed"
}
```

## Authentication

Currently, no authentication is implemented. All endpoints are publicly accessible.

## Rate Limiting

No rate limiting is currently implemented.

## Development

### Regenerating Documentation
If you modify API comments in the code:

```bash
# Install swag if not already installed
go install github.com/swaggo/swag/cmd/swag@latest

# Generate documentation
swag init -g cmd/server/main.go -o docs
```

### Code Comments Format
Use standard Swaggo annotations in your handler comments:

```go
// @Summary Get all menu items
// @Description Retrieves all menu items with optional filtering
// @Tags Menu Items
// @Accept json
// @Produce json
// @Param category query string false "Filter by category"
// @Success 200 {object} response.SuccessResponse{data=[]MenuItemResponse}
// @Failure 500 {object} response.ErrorResponse
// @Router /menu-items [get]
```

## Support

For API support, contact the development team or refer to the main README.md for additional documentation.