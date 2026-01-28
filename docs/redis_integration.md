# Redis Integration Guide

## Overview

The application includes Redis caching infrastructure for improved performance. Caching is implemented at the repository layer with automatic invalidation.

## Architecture

```
Application Layer
    ↓
Service Layer
    ↓
Repository Layer (with caching)
    ↓
Database (PostgreSQL)
    ↙
Redis Cache
```

## Cache Implementation

### Cache Interface
Located in `internal/cache/interface.go`:
- `Get()`, `Set()`, `Delete()` - Basic operations
- `HGet()`, `HSet()`, `HGetAll()` - Hash operations
- `LPush()`, `LRange()` - List operations
- `SAdd()`, `SMembers()` - Set operations
- `Expire()` - TTL management

### Redis Implementation
Located in `internal/cache/redis.go`:
- Uses `github.com/go-redis/redis/v8`
- Connection pooling configured
- Error handling and reconnection

## Cache Keys

### Menu Items
- `menu_item:{id}` - Individual menu items
- `menu_items:all` - All active menu items
- `menu_items:category:{category}` - Items by category
- `menu_items:available` - Available items only
- `menu_items:deleted` - Soft-deleted items

### Expiration
- Default: 10 minutes
- Configurable via `MenuItemExpiration`

## Cache Strategy

### Read Operations
1. Check cache first
2. If cache miss, query database
3. Store result in cache
4. Return data

### Write Operations
1. Execute database operation
2. Invalidate related cache keys
3. Return result

## Metrics

Cache hit/miss statistics available via:
```go
hits, misses := repository.GetCacheMetrics()
```

## Configuration

### Environment Variables
```bash
REDIS_ADDR=localhost:6379
REDIS_PASSWORD=          # Optional
REDIS_DB=0              # Database number
```

### Code Setup
```go
cache := cache.NewRedisCache("localhost:6379", "", 0)
// Or nil for no caching
cache := nil
```

## Enabling Redis

### 1. Install Redis
```bash
# Ubuntu/Debian
sudo apt install redis-server
sudo systemctl start redis-server

# macOS
brew install redis
brew services start redis

# Docker
docker run -d -p 6379:6379 redis:alpine
```

### 2. Update Application
In `cmd/server/main.go`, replace:
```go
var cacheClient cache.Cache = nil
```
With:
```go
cacheClient := cache.NewRedisCache("localhost:6379", "", 0)
```

### 3. Verify
Check logs for cache hits/misses and Redis connection messages.

## Cache Invalidation Rules

### Create Menu Item
- Clears: `menu_items:all`, `menu_items:available`

### Update Menu Item
- Clears: `menu_item:{id}`, `menu_items:all`, `menu_items:available`

### Delete Menu Item
- Clears: `menu_item:{id}`, `menu_items:all`, `menu_items:available`, `menu_items:deleted`

### Restore Menu Item
- Clears: `menu_item:{id}`, `menu_items:all`, `menu_items:available`, `menu_items:deleted`

## Monitoring

### Cache Performance
- Monitor hit/miss ratios
- Adjust expiration times based on usage patterns
- Scale Redis instance as needed

### Memory Usage
- Monitor Redis memory usage
- Set appropriate maxmemory policies
- Implement cache warming strategies

## Best Practices

1. **Cache Warming**: Pre-populate frequently accessed data
2. **TTL Strategy**: Set appropriate expiration times
3. **Error Handling**: Graceful degradation when Redis is unavailable
4. **Monitoring**: Track cache performance metrics
5. **Security**: Secure Redis with authentication and network restrictions

## Troubleshooting

### Connection Issues
- Verify Redis is running: `redis-cli ping`
- Check network connectivity
- Review connection string

### Cache Misses
- Check TTL settings
- Monitor invalidation logic
- Verify cache key naming

### Memory Issues
- Monitor Redis memory usage
- Adjust maxmemory settings
- Implement cache eviction policies