# JWT Authentication

## Overview

JWT (JSON Web Token) authentication is required for write operations on menu items and user management. This ensures that only authenticated users can modify data.

## How It Works

1. Login with email/password to receive JWT token
2. Include token in requests via cookie or Authorization header
3. Server validates token and grants access

## Login Process

### Request
```bash
POST /auth/login
Content-Type: application/json

{
  "email": "admin@agora.com",
  "password": "qwer1234"
}
```

### Response
```json
{
  "data": {
    "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "user": {
      "id": 1,
      "email": "admin@agora.com",
      "name": "Admin User",
      "role": "admin"
    }
  },
  "message": "Login successful"
}
```

## Token Usage

### Via Cookie (Recommended)
The server automatically sets an `accessToken` cookie on successful login.

### Via Authorization Header
```bash
Authorization: Bearer <token>
```

**Note**: The Authorization header supports both JWT (`Bearer <token>`) and API Key (`ApiKey <key>`) authentication.

## Required Endpoints

JWT is required for:
- `POST /menu-items` - Create menu item
- `PUT /menu-items/{id}` - Update menu item
- `DELETE /menu-items/{id}` - Delete menu item
- `POST /menu-items/{id}/restore` - Restore menu item
- `GET /menu-items/deleted` - List deleted items
- `GET /auth/profile` - Get user profile

## Token Claims

The JWT contains:
- `user_id`: User ID
- `email`: User email
- `role`: User role (admin/user)
- `exp`: Expiration time (24 hours)
- `iat`: Issued at time

## Example Requests

### Create Menu Item
```bash
curl -X POST http://localhost:3000/menu-items \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <jwt_token>" \
  -d '{"name": "Pizza", "price": "15.99", "category": "main"}'
```

### Or with Cookie
```bash
curl -X POST http://localhost:3000/menu-items \
  -H "Content-Type: application/json" \
  -H "Cookie: accessToken=<jwt_token>" \
  -d '{"name": "Pizza", "price": "15.99", "category": "main"}'
```

## Logout

### Request
```bash
POST /auth/logout
```

This clears the authentication cookie.

## Error Responses

### Missing Token
```json
{
  "code": 401,
  "error": "Unauthorized",
  "message": "Missing authentication token"
}
```

### Invalid Token
```json
{
  "code": 401,
  "error": "Unauthorized",
  "message": "Invalid token"
}
```

### Expired Token
```json
{
  "code": 401,
  "error": "Unauthorized",
  "message": "Token expired"
}
```

## Security Notes

- Tokens expire after 24 hours
- Use HTTPS in production
- Store tokens securely
- Implement token refresh if needed
- Monitor token usage and revoke if compromised