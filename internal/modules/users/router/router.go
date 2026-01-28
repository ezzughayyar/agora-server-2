package router

import (
	"github.com/gofiber/fiber/v2"

	"github.com/Zughayyar/agora-server/internal/middleware"
	"github.com/Zughayyar/agora-server/internal/modules/users/handler"
	"github.com/Zughayyar/agora-server/internal/modules/users/service"
)

// SetupRoutes configures user routes
func SetupRoutes(app *fiber.App, userService *service.UserService) {
	handlers := handler.NewUserHandlers(userService)

	// Public routes
	app.Post("/auth/login", handlers.Login)
	app.Post("/auth/logout", handlers.Logout)

	// Protected routes
	protected := app.Group("/auth", middleware.JWTMiddleware(userService))
	protected.Get("/profile", handlers.GetProfile)
}