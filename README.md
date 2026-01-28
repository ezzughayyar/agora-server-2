# 🍽️ Agora Restaurant Management API

A modern, scalable Go REST API server for restaurant menu management built with best practices, featuring comprehensive CRUD operations, soft delete support, and advanced filtering capabilities.

## 🎯 Overview

The Agora Restaurant Management API is a production-ready Go application that provides a complete solution for managing restaurant menu items. It features a clean architecture with proper separation of concerns, comprehensive error handling, and modern development practices.

### ✨ Key Features

- **🍽️ Menu Item Management**: Full CRUD operations with validation
- **📂 Category Organization**: Items categorized as appetizer, main, dessert, drink, side, or fast food
- **🔄 Soft Delete Support**: Delete and restore items without data loss
- **🔍 Advanced Filtering**: Search by name, filter by category, availability, and more
- **💰 Price Management**: Decimal-based pricing with validation
- **📊 Swagger Documentation**: Interactive API documentation
- **🔐 Security**: API key and JWT authentication, security headers
- **📚 Documentation**: Auto-generated Swagger docs with usage guides
- **📈 Health Monitoring**: Multiple health check endpoints
- **🔒 Production Ready**: Graceful shutdown, connection pooling, and error handling

## 🚀 Quick Start

### Prerequisites

- Go 1.24 or higher
- PostgreSQL 16.9 or higher
- Redis (optional, for caching)
- Make (optional, for using Makefile commands)

### Installation

1. **Clone the repository**:

   ```bash
   git clone <repository-url>
   cd agora-server
   ```

2. **Setup PostgreSQL**:

   ```bash
   # Run the setup script to start PostgreSQL and create database
   ./setup_postgres.sh
   ```

3. **Install dependencies**:

   ```bash
   go mod download
   ```

4. **Run database migrations**:

   ```bash
   go run ./cmd/migration -action migrate
   ```

5. **Start the server**:

   ```bash
   go run ./cmd/server
   ```

6. **Test the API**:
   ```bash
   curl http://localhost:3000/health
   ```

## 📡 API Endpoints

### Health Check

- **GET** `/health` - Basic health check
- **GET** `/health/db` - Health check with database status

Both endpoints return:

```json
{
  "service": "agora-server",
  "status": "healthy",
  "timestamp": "2025-06-28T18:44:41.864+03:00"
}
```

### Menu Items Management

#### Core CRUD Operations

- **GET** `/menu-items` - List all menu items
- **POST** `/menu-items` - Create a new menu item
- **GET** `/menu-items/{id}` - Get specific menu item
- **PUT** `/menu-items/{id}` - Update menu item
- **DELETE** `/menu-items/{id}` - Soft delete menu item

#### Advanced Operations

- **GET** `/menu-items/category/{category}` - Filter by category
- **GET** `/menu-items/deleted` - List soft-deleted items
- **POST** `/menu-items/{id}/restore` - Restore deleted item

#### Query Parameters

- `?category=main` - Filter by category
- `?available=true` - Show only available items
- `?include_deleted=true` - Include soft-deleted items
- `?search=pizza` - Search items by name

### API Documentation

- **GET** `/swagger/` - Interactive Swagger UI documentation (auto-generated)

## 🍽️ Menu Item Structure

```json
{
  "id": 1,
  "name": "Margherita Pizza",
  "description": "Classic tomato and mozzarella pizza",
  "price": "15.99",
  "category": "main",
  "is_available": true,
  "created_at": "2025-06-28T18:44:41.864+03:00",
  "updated_at": "2025-06-28T18:44:41.864+03:00"
}
```

### Supported Categories

- `appetizer` - Starters and appetizers
- `main` - Main course dishes
- `dessert` - Sweet treats and desserts
- `drink` - Beverages and drinks
- `side` - Side dishes and accompaniments
- `fast food` - Quick service items

## 🛠️ Available Commands

### Development

```bash
make dev           # 🔥 Start development with live reload
make test-api      # 🧪 Run API integration tests
go run ./cmd/server # 🖥️ Start server manually
```

### Build & Run

```bash
make run           # 🚀 Build and run production binary
make build         # 🔨 Build binary to bin/server
./bin/server       # ▶️ Run built binary
```

### Database Operations

```bash
make migrate       # 🗃️ Run database migrations
make migrate-rollback # ↩️ Rollback last migration
make migrate-status   # 📊 Check migration status
```

### Documentation

```bash
make swagger-generate # 📝 Generate Swagger API docs
```

### Code Quality

```bash
make prettier      # ✨ Format, vet, and lint code
make fmt           # 🎨 Format code
make vet           # 🔍 Vet code for issues
make lint          # 🔍 Run linter (requires golangci-lint)
```

## 🔧 Configuration

The application uses environment variables with sensible defaults. You can override them by setting environment variables.

### Default Configuration

```bash
# Application Configuration
APP_ENV=development          # Application environment
APP_PORT=3000               # Server port
APP_VERSION=1.0.0           # Application version

# Database Configuration (matches setup_postgres.sh)
DB_HOST=localhost           # Database host
DB_PORT=5432               # Database port
DB_NAME=agora_db           # Database name
DB_USER=agora_user         # Database user
DB_PASSWORD=agora_password # Database password
DB_SSL_MODE=disable        # SSL mode

# Database Connection Pool
DB_MAX_OPEN_CONNS=25                   # Maximum open connections
DB_MAX_IDLE_CONNS=5                    # Maximum idle connections
DB_CONN_MAX_LIFETIME_MINUTES=15        # Connection max lifetime
DB_CONN_MAX_IDLE_TIME_MINUTES=5        # Connection max idle time
```

### Production Deployment

For production deployment, set the appropriate environment variables in your deployment environment.

## 🏗️ Technical Architecture

### Project Structure

```
agora-server/
├── cmd/                    # Application entry points
│   ├── server/            # Main server application
│   └── migration/         # Database migration tool
├── modules/               # Modular application code
│   ├── health/            # Health check module
│   ├── menu/              # Menu management module
│   └── shared/            # Shared utilities
│       ├── errors/        # Custom error types
│       ├── middleware/    # Common middleware
│       └── response/      # Shared response utilities
├── internal/              # Private application code
│   ├── database/          # Database models and migrations
│   └── modules/           # Feature modules
│       ├── health/        # Health check module
│       ├── menu/          # Menu management module
│       │   └── repository/ # Data access layer
│       └── shared/        # Shared utilities
├── docs/                  # Swagger documentation
├── setup_postgres.sh      # PostgreSQL setup script
└── Makefile              # Development commands
```

### Technology Stack

- **Language**: Go 1.24+
- **Framework**: Fiber (Express-inspired web framework for Go)
- **Database**: PostgreSQL 16.9 with GORM ORM
- **Documentation**: Auto-generated Swagger/OpenAPI 3.0
- **Security**: API Key authentication, security headers, input sanitization
- **Caching**: Redis-ready cache layer
- **CI/CD**: GitHub Actions
- **Deployment**: AWS EC2

### Key Libraries

- **GORM**: Advanced ORM with associations and migrations
- **Fiber**: Fast web framework with middleware
- **Swaggo**: Auto-generated API documentation
- **Decimal**: Precise decimal arithmetic for pricing
- **Validator**: Request validation with struct tags
- **UUID**: Request ID generation for tracing
- **Redis**: Caching client
- **Logrus**: Production-ready structured logging
- **Prometheus**: Metrics collection (ready for integration)
- **Bluemonday**: XSS prevention via input sanitization

## 🐳 PostgreSQL Setup

### Quick Start with PostgreSQL

```bash
# Run the setup script to initialize PostgreSQL
./setup_postgres.sh

# Run migrations
go run ./cmd/migration -action migrate

# Start the server
go run ./cmd/server
```

## 🚀 Deployment

### Prerequisites
- Linux/Windows/macOS server
- PostgreSQL 16.9+
- Redis (optional, for caching)
- Go 1.24+ (for building)

### Deployment Steps

1. **Setup PostgreSQL**:
   ```bash
   # Install PostgreSQL
   sudo apt update
   sudo apt install postgresql postgresql-contrib

   # Create database and user
   sudo -u postgres createuser agora_user
   sudo -u postgres createdb agora_db -O agora_user
   sudo -u postgres psql -c "ALTER USER agora_user PASSWORD 'your_secure_password';"
   ```

2. **Setup Redis (optional)**:
   ```bash
   sudo apt install redis-server
   sudo systemctl start redis-server
   ```

3. **Build and Deploy**:
   ```bash
   # Clone and build
   git clone <repository-url>
   cd agora-server
   go mod tidy
   make build

   # Run migrations
   make migrate

   # Start server
   ./bin/server
   ```

### Environment Variables

Set these for production:

```bash
APP_ENV=production
APP_PORT=3000
DB_HOST=localhost
DB_USER=agora_user
DB_PASSWORD=your_secure_password
DB_NAME=agora_db
API_KEY=your-production-api-key
JWT_SECRET=your-jwt-secret-key
REDIS_ADDR=localhost:6379  # If using Redis
```

### Systemd Service

Create `/etc/systemd/system/agora-server.service`:

```ini
[Unit]
Description=Agora Restaurant API Server
After=network.target postgresql.service

[Service]
Type=simple
User=www-data
WorkingDirectory=/path/to/agora-server
ExecStart=/path/to/agora-server/bin/server
Restart=always
RestartSec=5

[Install]
WantedBy=multi-user.target
```

Then:
```bash
sudo systemctl enable agora-server
sudo systemctl start agora-server
```

## 🏛️ Architecture

The application follows Clean Architecture principles with clear separation of concerns:

### Layers
- **Handlers**: HTTP request/response handling (Fiber)
- **Services**: Business logic and domain rules
- **Repositories**: Data access and persistence (interfaces for testability)
- **Models**: Database entities and ORM mappings

### Key Principles
- **Dependency Injection**: Services depend on repository interfaces, not implementations
- **Single Responsibility**: Each layer has a specific purpose
- **Testability**: Interfaces allow for easy mocking in tests
- **Infrastructure Independence**: Business logic doesn't depend on external frameworks

## 🔒 Security

The application implements production-ready security measures:

### Authentication
- **API Key Authentication**: All endpoints except `/health` require `X-API-Key` header
- Configurable API key validation (set `API_KEY` environment variable)

### Security Headers
- **Content-Security-Policy**: Prevents XSS attacks
- **X-Frame-Options**: Prevents clickjacking
- **X-Content-Type-Options**: Prevents MIME sniffing
- **X-XSS-Protection**: Enables XSS filtering
- **Strict-Transport-Security**: Enforces HTTPS
- **Referrer-Policy**: Controls referrer information

### Input Validation & Sanitization
- **Request Validation**: Uses `go-playground/validator` with struct tags
- **XSS Prevention**: Input sanitization with `bluemonday`
- **SQL Injection Prevention**: GORM's parameterized queries

### Other Security Features
- **Request ID Tracing**: Unique IDs for request tracking
- **CORS Configuration**: Production-safe CORS settings
- **Rate Limiting Ready**: Infrastructure prepared for rate limiting

## 🛠️ Error Handling

The application uses custom error types for consistent error responses:

- `NotFoundError`: 404 Not Found
- `ValidationError`: 400 Bad Request (validation failures)
- `ConflictError`: 409 Conflict
- `InternalServerError`: 500 Internal Server Error
- `BadRequestError`: 400 Bad Request

Errors are automatically mapped to appropriate HTTP status codes and JSON responses.

## 📚 API Documentation

See [swagger.md](swagger.md) for detailed instructions on accessing and using the API documentation.

## 🔄 Caching Layer

The application includes a Redis caching layer (ready for future use):

- **Cache Interface**: `internal/cache/interface.go` - Defines caching operations
- **Redis Implementation**: `internal/cache/redis.go` - Redis-based cache implementation
- **Repository Integration**: Menu repository includes caching logic with invalidation
- **Metrics**: Cache hit/miss counters available via `repository.GetCacheMetrics()`

**Note**: Caching is implemented but not enabled in services yet. Uncomment the cache initialization in `cmd/server/main.go` when Redis is available.

## 🔥 Development Workflow

1. **Setup database**:

   ```bash
   ./setup_postgres.sh
   ```

2. **Run migrations**:

   ```bash
   go run ./cmd/migration -action migrate
   ```

3. **Start development server**:

   ```bash
   go run ./cmd/server
   ```

4. **Edit your code** - Restart the server manually or use a tool like `air` for auto-reload

5. **Test your changes** - Use curl with X-API-Key header or REST client

6. **Deploy** - Build binaries and deploy to your server with Redis for caching

## 📚 API Examples

### Create a Menu Item

```bash
curl -X POST http://localhost:3000/menu-items \
  -H "Content-Type: application/json" \
  -H "X-API-Key: your-api-key-here" \
  -d '{
    "name": "Margherita Pizza",
    "description": "Classic tomato and mozzarella pizza",
    "price": "15.99",
    "category": "main",
    "is_available": true
  }'
```

### List All Items

```bash
curl -H "X-API-Key: your-api-key-here" http://localhost:3000/menu-items
```

### Filter by Category

```bash
curl -H "X-API-Key: your-api-key-here" "http://localhost:3000/menu-items?category=main"
```

### Search Items

```bash
curl -H "X-API-Key: your-api-key-here" "http://localhost:3000/menu-items?search=pizza"
```

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Run quality checks: `make prettier`
5. Submit a pull request

## 📄 License

This project is licensed under the MIT License - see the LICENSE file for details.

## 🆘 Support

For support and questions:

- 📧 Email: support@agora-restaurant.com
- 🌐 Website: https://agora-restaurant.com/support
- 📖 Documentation: http://localhost:3000/swagger/ (when running locally)
