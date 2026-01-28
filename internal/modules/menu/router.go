package menu

import (
	"gorm.io/gorm"

	"github.com/gofiber/fiber/v2"

	"github.com/Zughayyar/agora-server/internal/cache"
	"github.com/Zughayyar/agora-server/internal/middleware"
	"github.com/Zughayyar/agora-server/internal/modules/users/service"
)

// SetupRoutes configures all menu item routes
func SetupRoutes(app *fiber.App, db *gorm.DB, cache cache.Cache, userService *service.UserService) {
	// Initialize handlers
	handlers := NewMenuItemHandlers(db, cache)

	// Read routes (API key auth)
	app.Get("/menu-items", middleware.AuthMiddleware(userService, true), handlers.GetAllMenuItems)
	app.Get("/menu-items/category/:category", middleware.AuthMiddleware(userService, true), handlers.GetMenuItemsByCategory)
	app.Get("/menu-items/:id", middleware.AuthMiddleware(userService, true), handlers.GetMenuItemByID)

	// Write routes (JWT auth)
	protected := app.Group("/menu-items", middleware.AuthMiddleware(userService, true))
	protected.Post("", handlers.CreateMenuItem)
	protected.Put("/:id", handlers.UpdateMenuItem)
	protected.Delete("/:id", handlers.DeleteMenuItem)
	protected.Post("/:id/restore", handlers.RestoreMenuItem)
	protected.Get("/deleted", handlers.GetDeletedMenuItems)
}