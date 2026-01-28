package health

import (
	"context"
	"time"

	"github.com/gofiber/fiber/v2"

	"github.com/Zughayyar/agora-server/internal/database"

	"gorm.io/gorm"
)

// HealthResponse represents the JSON response for health check
type HealthResponse struct {
	Service   string               `json:"service"`
	Status    string               `json:"status"`
	Timestamp time.Time            `json:"timestamp"`
	Database  DatabaseHealthStatus `json:"database"`
}

// DatabaseHealthStatus represents database health information
type DatabaseHealthStatus struct {
	Status       string `json:"status"`
	ResponseTime int64  `json:"response_time_ms"`
	Error        string `json:"error,omitempty"`
}

// HealthHandler handles the root route and returns a hello message
// @Summary Basic health check
// @Description Returns the basic health status of the service
// @Tags Health
// @Produce json
// @Success 200 {object} HealthResponse "Service is healthy"
// @Router /health [get]
func HealthHandler(c *fiber.Ctx) error {
	response := HealthResponse{
		Service:   "agora-server",
		Status:    "healthy",
		Timestamp: time.Now(),
		Database: DatabaseHealthStatus{
			Status: "healthy",
		},
	}

	return c.JSON(response)
}

// HealthHandlerWithDB handles health check with database connectivity check
// @Summary Comprehensive health check
// @Description Returns the health status of the service including database connectivity
// @Tags Health
// @Produce json
// @Success 200 {object} HealthResponse "Service and database are healthy"
// @Failure 503 {object} HealthResponse "Service is degraded (database issues)"
// @Router /health/db [get]
func HealthHandlerWithDB(db *gorm.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		resp := HealthResponse{
			Service:   "agora-server",
			Status:    "healthy",
			Timestamp: time.Now(),
		}

		// Check database health
		start := time.Now()
		ctx, cancel := context.WithTimeout(c.Context(), 5*time.Second)
		defer cancel()

		if err := database.HealthCheck(ctx, db); err != nil {
			resp.Database = DatabaseHealthStatus{
				Status:       "unhealthy",
				ResponseTime: time.Since(start).Milliseconds(),
				Error:        err.Error(),
			}
			resp.Status = "degraded" // Overall service is degraded if DB is down
			return c.Status(fiber.StatusServiceUnavailable).JSON(resp)
		} else {
			resp.Database = DatabaseHealthStatus{
				Status:       "healthy",
				ResponseTime: time.Since(start).Milliseconds(),
			}
		}

		return c.JSON(resp)
	}
}