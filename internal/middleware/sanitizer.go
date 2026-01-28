package middleware

import (
	"github.com/gofiber/fiber/v2"
	"github.com/microcosm-cc/bluemonday"
)

// SanitizeInput sanitizes user input to prevent XSS
func SanitizeInput() fiber.Handler {
	p := bluemonday.UGCPolicy()

	return func(c *fiber.Ctx) error {
		// Sanitize query parameters by modifying context
		queries := c.Queries()
		for key, value := range queries {
			sanitized := p.Sanitize(value)
			// Note: This is a basic sanitization; in production, consider more comprehensive input validation
			c.Request().URI().QueryArgs().Set(key, sanitized)
		}

		return c.Next()
	}
}

// SanitizeString sanitizes a string
func SanitizeString(input string) string {
	p := bluemonday.UGCPolicy()
	return p.Sanitize(input)
}