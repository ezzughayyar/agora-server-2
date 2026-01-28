# Agora Restaurant Management API - Documentation

## Overview

This directory contains comprehensive documentation for the Agora Restaurant Management API, a production-ready REST API built with Go, Fiber, and GORM.

## Documentation Files

### 📚 API Documentation
- **[swagger.md](../swagger.md)** - How to access and use Swagger UI documentation
- **[API Key Authentication](api_key_auth.md)** - Guide for API key-based authentication
- **[JWT Authentication](jwt_auth.md)** - Guide for JWT token-based authentication

### 🔧 Technical Guides
- **[Redis Integration](redis_integration.md)** - Setting up and using Redis caching

## Quick Start

1. **Start the server**:
   ```bash
   make run
   ```

2. **Access Swagger UI**:
   - Open: `http://localhost:3000/swagger/`
   - View interactive API documentation

3. **Run integration tests**:
   ```bash
   make test-api
   ```

## Authentication

The API uses dual authentication:

- **API Keys**: For read operations (GET requests)
- **JWT Tokens**: For write operations (POST/PUT/DELETE requests)

See the respective authentication guides for detailed usage.

## Architecture

- **Framework**: Fiber (Go web framework)
- **ORM**: GORM (database operations)
- **Cache**: Redis (optional, for performance)
- **Auth**: JWT + API Keys
- **Security**: Input sanitization, security headers

## Development

- Run `make swagger-generate` to update API docs
- Use `make test-api` for integration testing
- Check logs for request tracing and error details

## Support

For issues or questions:
- Check the main [README.md](../README.md)
- Review the Swagger documentation
- Check server logs for detailed error information