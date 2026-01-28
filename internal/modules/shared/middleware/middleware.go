package middleware

import (
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	log "github.com/sirupsen/logrus"

	"github.com/Zughayyar/agora-server/internal/modules/shared/errors"
	"github.com/Zughayyar/agora-server/internal/modules/shared/response"
)

// RequestIDMiddleware generates a unique request ID for each request,
// sets it in the response header, and logs the request/response.
func RequestIDMiddleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		// Generate unique request ID
		requestID := uuid.New().String()

		// Set request ID in context and response header
		c.Locals("requestId", requestID)
		c.Set("X-Request-ID", requestID)

		// Log request start (only for non-health endpoints to reduce noise)
		start := time.Now()
		path := c.Path()
		if path != "/health" && path != "/health/db" {
			log.WithFields(log.Fields{
				"requestId":  requestID,
				"method":     c.Method(),
				"path":       path,
				"remoteAddr": c.IP(),
			}).Debug("Request started")
		}

		// Process request
		err := c.Next()

		// Handle custom errors
		if err != nil {
			if appErr, ok := errors.IsAppError(err); ok {
				log.WithFields(log.Fields{
					"requestId": requestID,
					"method":    c.Method(),
					"path":      path,
					"error":     appErr.Message,
					"type":      appErr.Type,
					"code":      appErr.Code,
					"duration":  time.Since(start).String(),
				}).Error("Request failed with app error")
				return response.SendError(c, appErr.Message, appErr.Code)
			} else {
				log.WithFields(log.Fields{
					"requestId": requestID,
					"method":    c.Method(),
					"path":      path,
					"error":     err.Error(),
					"duration":  time.Since(start).String(),
				}).Error("Request failed with unexpected error")
			}
		}

		// Log response only for errors or non-200 status
		duration := time.Since(start)
		status := c.Response().StatusCode()
		if status >= 400 || path == "/auth/login" || path == "/auth/logout" {
			log.WithFields(log.Fields{
				"requestId": requestID,
				"method":    c.Method(),
				"path":      path,
				"status":    status,
				"duration":  duration.String(),
			}).Info("Request completed")
		}

		return err
	}
}