package menu

import (
	"strconv"
	"strings"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/sirupsen/logrus"
	log "github.com/sirupsen/logrus"
	"gorm.io/gorm"

	"github.com/Zughayyar/agora-server/internal/cache"
	appErrors "github.com/Zughayyar/agora-server/internal/modules/shared/errors"
	"github.com/Zughayyar/agora-server/internal/modules/menu/repository"
	"github.com/Zughayyar/agora-server/internal/modules/shared/response"
)

// MenuItemHandlers contains Fiber handlers for menu item operations
type MenuItemHandlers struct {
	service   *MenuItemService
	validator *validator.Validate
}

// NewMenuItemHandlers creates a new menu item handlers instance
func NewMenuItemHandlers(db *gorm.DB, cache cache.Cache) *MenuItemHandlers {
	repo := repository.NewMenuItemRepository(db, cache)
	return &MenuItemHandlers{
		service:   NewMenuItemService(repo),
		validator: validator.New(),
	}
}

// CreateMenuItem handles POST /api/v1/menu-items
// @Summary Create a new menu item
// @Description Creates a new menu item with the provided details
// @Tags Menu Items
// @Accept json
// @Produce json
// @Param item body CreateMenuItemRequest true "Menu item details"
// @Success 201 {object} response.SuccessResponse{data=MenuItemResponse} "Menu item created successfully"
// @Failure 400 {object} response.ErrorResponse "Invalid request format"
// @Failure 500 {object} response.ErrorResponse "Internal server error"
// @Router /menu-items [post]
func (h *MenuItemHandlers) CreateMenuItem(c *fiber.Ctx) error {
	log.Info("CreateMenuItem called")
	var req CreateMenuItemRequest

	// Parse JSON request body
	if err := c.BodyParser(&req); err != nil {
		log.WithError(err).Warn("Failed to parse request body")
		return appErrors.NewBadRequestError("Invalid JSON format")
	}
	log.WithField("price", req.Price).Info("Parsed request")

	// Validate the request
	if err := h.validator.Struct(&req); err != nil {
		log.WithError(err).Warn("Validation failed")
		return appErrors.NewValidationError("Validation failed: " + err.Error())
	}
	log.Info("Validation passed")

	// Create menu item using service
	item, err := h.service.CreateMenuItem(c.Context(), req)
	if err != nil {
		log.WithError(err).Error("Service failed")
		return appErrors.NewInternalServerError(err.Error())
	}

	log.Info("Service succeeded")

	// Return created item
	return response.SendSuccess(c, item, "Menu item created successfully", fiber.StatusCreated)
}

// GetAllMenuItems handles GET /api/v1/menu-items
// @Summary Get all menu items
// @Description Retrieves all menu items with optional filtering by category, availability, or search term
// @Tags Menu Items
// @Accept json
// @Produce json
// @Param category query string false "Filter by category (appetizer, main, dessert, drink, side, fast food)"
// @Param available query boolean false "Filter by availability (true/false)"
// @Param include_deleted query boolean false "Include soft-deleted items (true/false)"
// @Param search query string false "Search term to filter menu items"
// @Success 200 {object} response.SuccessResponse{data=[]MenuItemResponse} "Menu items retrieved successfully"
// @Failure 500 {object} response.ErrorResponse "Internal server error"
// @Router /menu-items [get]
func (h *MenuItemHandlers) GetAllMenuItems(c *fiber.Ctx) error {
	// Check query parameters for filtering
	category := c.Query("category")
	availableOnly := c.Query("available") == "true"
	includeDeleted := c.Query("include_deleted") == "true"
	search := c.Query("search")

	var items []MenuItemResponse
	var err error

	// Handle different query scenarios
	switch {
	case search != "":
		items, err = h.service.SearchMenuItems(c.Context(), search)
	case category != "":
		items, err = h.service.GetMenuItemsByCategory(c.Context(), category)
	case availableOnly:
		items, err = h.service.GetAvailableMenuItems(c.Context())
	case includeDeleted:
		items, err = h.service.GetAllMenuItemsWithDeleted(c.Context())
	default:
		items, err = h.service.GetAllMenuItems(c.Context())
	}

	if err != nil {
		log.WithFields(logrus.Fields{
			"category":        category,
			"available_only":  availableOnly,
			"include_deleted": includeDeleted,
			"search":          search,
		}).WithError(err).Error("Failed to retrieve menu items")
		return appErrors.NewInternalServerError(err.Error())
	}

	return response.SendSuccess(c, items, "Menu items retrieved successfully", fiber.StatusOK)
}

// GetMenuItemByID handles GET /api/v1/menu-items/{id}
// @Summary Get menu item by ID
// @Description Retrieves a specific menu item by its ID
// @Tags Menu Items
// @Accept json
// @Produce json
// @Param id path int true "Menu item ID"
// @Success 200 {object} response.SuccessResponse{data=MenuItemResponse} "Menu item retrieved successfully"
// @Failure 400 {object} response.ErrorResponse "Invalid menu item ID"
// @Failure 404 {object} response.ErrorResponse "Menu item not found"
// @Failure 500 {object} response.ErrorResponse "Internal server error"
// @Router /menu-items/{id} [get]
func (h *MenuItemHandlers) GetMenuItemByID(c *fiber.Ctx) error {
	// Extract ID from URL path
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return appErrors.NewBadRequestError("Invalid menu item ID")
	}

	// Get menu item by ID
	item, err := h.service.GetMenuItemByID(c.Context(), id)
	if err != nil {
		if strings.Contains(err.Error(), "no rows") {
			log.WithField("id", id).Warn("Menu item not found")
			return appErrors.NewNotFoundError("Menu item not found")
		}
		log.WithField("id", id).WithError(err).Error("Failed to get menu item by ID")
		return appErrors.NewInternalServerError(err.Error())
	}

	return response.SendSuccess(c, item, "Menu item retrieved successfully", fiber.StatusOK)
}

// UpdateMenuItem handles PUT /api/v1/menu-items/{id}
// @Summary Update menu item
// @Description Updates an existing menu item with the provided details
// @Tags Menu Items
// @Accept json
// @Produce json
// @Param id path int true "Menu item ID"
// @Param item body UpdateMenuItemRequest true "Updated menu item details"
// @Success 200 {object} response.SuccessResponse{data=MenuItemResponse} "Menu item updated successfully"
// @Failure 400 {object} response.ErrorResponse "Invalid request format or menu item ID"
// @Failure 404 {object} response.ErrorResponse "Menu item not found"
// @Failure 500 {object} response.ErrorResponse "Internal server error"
// @Router /menu-items/{id} [put]
func (h *MenuItemHandlers) UpdateMenuItem(c *fiber.Ctx) error {
	// Extract ID from URL path
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return appErrors.NewBadRequestError("Invalid menu item ID")
	}

	// Parse JSON request body
	var req UpdateMenuItemRequest
	if err := c.BodyParser(&req); err != nil {
		return appErrors.NewBadRequestError("Invalid JSON format")
	}

	// Update menu item
	item, err := h.service.UpdateMenuItem(c.Context(), id, req)
	if err != nil {
		if strings.Contains(err.Error(), "no rows") {
			log.WithField("id", id).Warn("Menu item not found for update")
			return appErrors.NewNotFoundError("Menu item not found")
		}
		return appErrors.NewInternalServerError(err.Error())
	}

	return response.SendSuccess(c, item, "Menu item updated successfully", fiber.StatusOK)
}

// DeleteMenuItem handles DELETE /api/v1/menu-items/{id}
// @Summary Delete menu item
// @Description Soft deletes a menu item (can be restored) or permanently deletes with force=true
// @Tags Menu Items
// @Accept json
// @Produce json
// @Param id path int true "Menu item ID"
// @Param force query boolean false "Permanently delete the item (true/false)"
// @Success 200 {object} response.SuccessResponse "Menu item deleted successfully"
// @Failure 400 {object} response.ErrorResponse "Invalid menu item ID"
// @Failure 404 {object} response.ErrorResponse "Menu item not found"
// @Failure 500 {object} response.ErrorResponse "Internal server error"
// @Router /menu-items/{id} [delete]
func (h *MenuItemHandlers) DeleteMenuItem(c *fiber.Ctx) error {
	// Extract ID from URL path
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return appErrors.NewBadRequestError("Invalid menu item ID")
	}

	// Check if force delete is requested
	forceDelete := c.Query("force") == "true"

	if forceDelete {
		// Permanently delete
		err = h.service.ForceDeleteMenuItem(c.Context(), id)
	} else {
		// Soft delete
		err = h.service.SoftDeleteMenuItem(c.Context(), id)
	}

	if err != nil {
		if strings.Contains(err.Error(), "no rows") {
			log.WithField("id", id).Warn("Menu item not found for deletion")
			return appErrors.NewNotFoundError("Menu item not found")
		}
		return appErrors.NewInternalServerError(err.Error())
	}

	message := "Menu item deleted successfully"
	if forceDelete {
		message = "Menu item permanently deleted"
	}

	return response.SendSuccess(c, nil, message, fiber.StatusOK)
}

// RestoreMenuItem handles POST /api/v1/menu-items/{id}/restore
func (h *MenuItemHandlers) RestoreMenuItem(c *fiber.Ctx) error {
	// Extract ID from URL path
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return appErrors.NewBadRequestError("Invalid menu item ID")
	}

	// Restore menu item
	item, err := h.service.RestoreMenuItem(c.Context(), id)
	if err != nil {
		if strings.Contains(err.Error(), "no rows") {
			log.WithField("id", id).Warn("Menu item not found for restoration")
			return appErrors.NewNotFoundError("Menu item not found")
		}
		if strings.Contains(err.Error(), "not deleted") {
			log.WithField("id", id).Warn("Attempted to restore non-deleted menu item")
			return appErrors.NewBadRequestError("Menu item is not deleted")
		}
		return appErrors.NewInternalServerError(err.Error())
	}

	return response.SendSuccess(c, item, "Menu item restored successfully", fiber.StatusOK)
}

// GetDeletedMenuItems handles GET /api/v1/menu-items/deleted
func (h *MenuItemHandlers) GetDeletedMenuItems(c *fiber.Ctx) error {
	items, err := h.service.GetDeletedMenuItems(c.Context())
	if err != nil {
		return appErrors.NewInternalServerError(err.Error())
	}

	return response.SendSuccess(c, items, "Deleted menu items retrieved successfully", fiber.StatusOK)
}

// GetMenuItemsByCategory handles GET /api/v1/items/category/{category}
func (h *MenuItemHandlers) GetMenuItemsByCategory(c *fiber.Ctx) error {
	// Extract category from URL path
	category := c.Params("category")
	if category == "" {
		return appErrors.NewBadRequestError("Category parameter is required")
	}

	// Validate category
	validCategories := map[string]bool{
		"appetizer": true,
		"main":      true,
		"dessert":   true,
		"drink":     true,
		"side":      true,
		"fast food": true,
	}

	if !validCategories[category] {
		return appErrors.NewBadRequestError("Invalid category. Must be one of: appetizer, main, dessert, drink, side, fast food")
	}

	// Get menu items by category
	items, err := h.service.GetMenuItemsByCategory(c.Context(), category)
	if err != nil {
		return appErrors.NewInternalServerError(err.Error())
	}

	return response.SendSuccess(c, items, "Menu items retrieved successfully", fiber.StatusOK)
}

