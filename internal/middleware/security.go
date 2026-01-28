package middleware

import (
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
)

// SecurityHeaders adds production-ready security headers
func SecurityHeaders() fiber.Handler {
	return func(c *fiber.Ctx) error {
		// Relax CSP for Swagger UI
		if strings.HasPrefix(c.Path(), "/swagger/") {
			c.Set("Content-Security-Policy", "default-src 'self' 'unsafe-inline' https: data: blob:; style-src 'self' 'unsafe-inline' https://fonts.googleapis.com; font-src 'self' https://fonts.gstatic.com; script-src 'self' 'unsafe-inline' https:;")
		} else {
			// Strict CSP for other routes
			c.Set("Content-Security-Policy", "default-src 'self'")
		}

		// Other security headers
		c.Set("X-Content-Type-Options", "nosniff")
		c.Set("X-Frame-Options", "DENY")
		c.Set("X-XSS-Protection", "1; mode=block")
		c.Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
		c.Set("Referrer-Policy", "strict-origin-when-cross-origin")

		return c.Next()
	}
}

// CORSConfig returns production CORS config
func CORSConfig() cors.Config {
	return cors.Config{
		AllowOrigins:     "https://yourdomain.com", // Change to your domain
		AllowMethods:     "GET,POST,PUT,DELETE,OPTIONS",
		AllowHeaders:     "Origin,Content-Type,Accept,Authorization,X-API-Key",
		AllowCredentials: true,
		MaxAge:           86400, // 24 hours
	}
}

// APIKeyAuth middleware for API key authentication (deprecated, use AuthMiddleware)
func APIKeyAuth() fiber.Handler {
	return func(c *fiber.Ctx) error {
		// This is now handled by AuthMiddleware
		return c.Next()
	}
}