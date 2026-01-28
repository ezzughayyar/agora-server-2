package main

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/Zughayyar/agora-server/internal/cache"
	"github.com/Zughayyar/agora-server/internal/database"
	"github.com/Zughayyar/agora-server/internal/middleware"
	"github.com/Zughayyar/agora-server/internal/modules/health"
	"github.com/Zughayyar/agora-server/internal/modules/menu"
	"github.com/Zughayyar/agora-server/internal/modules/users/repository"
	"github.com/Zughayyar/agora-server/internal/modules/users/router"
	"github.com/Zughayyar/agora-server/internal/modules/users/service"
	reqMiddleware "github.com/Zughayyar/agora-server/internal/modules/shared/middleware"

	// Swagger imports
	_ "github.com/Zughayyar/agora-server/docs" // This will be generated

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/gofiber/swagger"
	log "github.com/sirupsen/logrus"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	models "github.com/Zughayyar/agora-server/internal/database/models"
)


// @title Agora Restaurant Management API
// @version 1.0
// @description A RESTful API for restaurant menu management
// @termsOfService https://agora-restaurant.com/terms
// @contact.name API Support
// @contact.url https://agora-restaurant.com/support
// @contact.email support@agora-restaurant.com
// @license.name MIT
// @license.url https://opensource.org/licenses/MIT
// @host localhost:3000
// @BasePath /api/v1
// @schemes http https
func main() {
	// Setup logrus logger
	log.SetFormatter(&log.TextFormatter{
		ForceColors:   true,
		FullTimestamp: true,
	})
	if os.Getenv("APP_ENV") == "development" {
		log.SetLevel(log.DebugLevel)
	} else {
		log.SetLevel(log.InfoLevel)
	}

	// Initialize database with connection pooling
	db, err := initDatabase()
	if err != nil {
		log.WithError(err).Error("Failed to initialize database")
		os.Exit(1)
	}
	defer func() {
		if err := database.Close(db); err != nil {
			log.WithError(err).Error("Failed to close database connection")
		}
	}()

	// Auto-migrate database schema
	if err := db.AutoMigrate(&models.User{}, &models.MenuItem{}); err != nil {
		log.WithError(err).Fatal("Failed to migrate database")
	}

	// Initialize cache (nil for now, Redis not running)
	var cacheClient cache.Cache = nil // cache.NewRedisCache("localhost:6379", "", 0)

	// Seed admin user
	if err := seedAdminUser(db); err != nil {
		log.WithError(err).Fatal("Failed to seed admin user")
	}

	// Initialize user service
	userRepo := repository.NewUserRepository(db)
	userService := service.NewUserService(userRepo, "your-jwt-secret-key") // TODO: Load from env

	appName := "Agora Restaurant Management API"
	appVersion := os.Getenv("APP_VERSION")
	appPort := os.Getenv("APP_PORT")
	if appPort == "" {
		appPort = "3000"
	}
	appEnv := os.Getenv("APP_ENV")

	// Create Fiber app
	app := fiber.New(fiber.Config{
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			code := fiber.StatusInternalServerError
			if e, ok := err.(*fiber.Error); ok {
				code = e.Code
			}
			return c.Status(code).JSON(fiber.Map{
				"error":   "Internal Server Error",
				"message": err.Error(),
				"code":    code,
			})
		},
	})

	// Apply global middleware
	app.Use(recover.New())
	app.Use(middleware.SecurityHeaders())
	app.Use(middleware.SanitizeInput())
	app.Use(reqMiddleware.RequestIDMiddleware())
	app.Use(cors.New(middleware.CORSConfig()))

	// Setup routes
	health.SetupRoutes(app, db)
	menu.SetupRoutes(app, db, cacheClient, userService)
	router.SetupRoutes(app, userService)

	// Swagger UI
	app.Get("/swagger/*", swagger.New())

	// Prometheus metrics (placeholder)
	// app.Get("/metrics", promhttp.Handler()) // Need fiber adapter

	// Catch-all 404 handler
	app.Use(func(c *fiber.Ctx) error {
		log.WithFields(log.Fields{
			"method": c.Method(),
			"path":   c.Path(),
		}).Warn("Route not found")
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error":   "Not Found",
			"message": "Cannot " + c.Method() + " " + c.Path(),
			"code":    fiber.StatusNotFound,
		})
	})

	// Start server in a goroutine for graceful shutdown
	go func() {
		log.WithFields(log.Fields{
			"app":     appName,
			"version": appVersion,
			"port":    appPort,
			"env":     appEnv,
		}).Info("🚀 Agora Server starting")

		log.WithFields(log.Fields{
			"root": "http://localhost:" + appPort + "/health",
			"db":   "http://localhost:" + appPort + "/health/db",
		}).Info("🏥 Health endpoints available")

		if err := app.Listen(":" + appPort); err != nil {
			log.WithError(err).Fatal("Server failed to start")
		}
	}()

	// Wait for interrupt signal for graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info("Shutting down server...")

	if err := app.Shutdown(); err != nil {
		log.WithError(err).Error("Server forced to shutdown")
		os.Exit(1)
	}

	log.Info("Server exited gracefully")
}

// seedAdminUser creates the admin user if not exists
func seedAdminUser(db *gorm.DB) error {
	var count int64
	db.Model(&models.User{}).Where("email = ?", "admin@agora.com").Count(&count)
	if count > 0 {
		return nil // Already exists
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte("qwer1234"), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	admin := models.User{
		Email:    "admin@agora.com",
		Password: string(hashedPassword),
		Name:     "Admin User",
		Role:     "admin",
	}

	return db.Create(&admin).Error
}

// initDatabase initializes the database connection
func initDatabase() (*gorm.DB, error) {
	// Load database configuration from environment
	config := database.LoadConfig()

	// Create database connection with optimized connection pooling
	db, err := database.NewConnection(config)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	return db, nil
}
