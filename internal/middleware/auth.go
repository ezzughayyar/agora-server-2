package middleware

import (
	"strings"

	"github.com/gofiber/fiber/v2"
	log "github.com/sirupsen/logrus"

	appErrors "github.com/Zughayyar/agora-server/internal/modules/shared/errors"
	"github.com/Zughayyar/agora-server/internal/modules/users/service"
)

// AuthMiddleware handles both API key and JWT authentication
func AuthMiddleware(userService *service.UserService, requireAuth bool) fiber.Handler {
	return func(c *fiber.Ctx) error {
		// Skip auth for public endpoints
		path := c.Path()
		if path == "/health" || path == "/health/db" ||
		   strings.HasPrefix(path, "/auth/") ||
		   strings.HasPrefix(path, "/swagger/") {
			return c.Next()
		}

		// If auth not required for this route, skip
		if !requireAuth {
			return c.Next()
		}

		// Check Authorization header
		authHeader := c.Get("Authorization")
		log.Debugf("Auth header: %s", authHeader)
		if authHeader == "" {
			return appErrors.NewBadRequestError("Missing Authorization header")
		}

		if strings.HasPrefix(authHeader, "Bearer ") {
			// JWT authentication
			token := strings.TrimPrefix(authHeader, "Bearer ")
			claims, err := userService.ValidateToken(token)
			if err != nil {
				log.WithError(err).Warn("Invalid JWT token")
				return appErrors.NewBadRequestError("Invalid JWT token")
			}

			// Set user in context
			user := &service.UserProfile{
				ID:    claims.UserID,
				Email: claims.Email,
				Role:  claims.Role,
			}
			c.Locals("user", user)

		} else if strings.HasPrefix(authHeader, "ApiKey ") {
			// API key authentication
			apiKey := strings.TrimPrefix(authHeader, "ApiKey ")
			expectedKey := "your-api-key-here" // TODO: Load from env
			if apiKey != expectedKey {
				log.WithField("provided_key", apiKey[:min(10, len(apiKey))]+"...").Warn("Invalid API key")
				return appErrors.NewBadRequestError("Invalid API key")
			}

		} else {
			return appErrors.NewBadRequestError("Invalid Authorization header format. Use 'Bearer <token>' or 'ApiKey <key>'")
		}

		return c.Next()
	}
}

// Helper function
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// JWTMiddleware validates JWT token (legacy, use AuthMiddleware instead)
func JWTMiddleware(userService *service.UserService) fiber.Handler {
	return AuthMiddleware(userService, true)
}