package health

import (
	"gorm.io/gorm"

	"github.com/gofiber/fiber/v2"
)

// SetupRoutes configures health check routes
func SetupRoutes(app *fiber.App, db *gorm.DB) {
	// Root level health check (simple, no database dependency)
	app.Get("/health", HealthHandler)

	// Health check with database
	app.Get("/health/db", HealthHandlerWithDB(db))
}