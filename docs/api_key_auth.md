# API Key Authentication

## Overview

API Key authentication is required for read operations on menu items. This ensures that only authorized applications can access menu data.

## How It Works

1. Include the `Authorization: ApiKey <your-api-key>` header in your requests
2. The server validates the API key against configured values
3. Access is granted if the key is valid

## Required Endpoints

API Key authentication is required for:
- `GET /menu-items` - List all menu items
- `GET /menu-items/{id}` - Get specific menu item
- `GET /menu-items/category/{category}` - Filter by category

## Example Request

```bash
curl -H "Authorization: ApiKey your-api-key-here" \
     http://localhost:3000/menu-items
```

## Configuration

- Default API key: `your-api-key-here`
- In production, set via environment variable or database
- Multiple keys can be supported for different applications

## Error Responses

### Missing API Key
```json
{
  "code": 401,
  "error": "Unauthorized",
  "message": "Missing API key"
}
```

### Invalid API Key
```json
{
  "code": 401,
  "error": "Unauthorized",
  "message": "Invalid API key"
}
```

## Security Notes

- API keys should be kept secret
- Rotate keys regularly
- Use HTTPS in production
- Monitor API key usage