package handler

import (
	"github.com/gofiber/fiber/v2"
	"github.com/sirupsen/logrus"
	log "github.com/sirupsen/logrus"

	appErrors "github.com/Zughayyar/agora-server/internal/modules/shared/errors"
	"github.com/Zughayyar/agora-server/internal/modules/shared/response"
	"github.com/Zughayyar/agora-server/internal/modules/users/service"
)

// UserHandlers contains Fiber handlers for user operations
type UserHandlers struct {
	service *service.UserService
}

// NewUserHandlers creates a new user handlers instance
func NewUserHandlers(svc *service.UserService) *UserHandlers {
	return &UserHandlers{
		service: svc,
	}
}

// Login handles user login
// @Summary User login
// @Description Authenticates user and returns JWT token
// @Tags Users
// @Accept json
// @Produce json
// @Param credentials body service.LoginRequest true "Login credentials"
// @Success 200 {object} response.SuccessResponse{data=service.LoginResponse} "Login successful"
// @Failure 400 {object} response.ErrorResponse "Invalid request"
// @Failure 401 {object} response.ErrorResponse "Invalid credentials"
// @Router /auth/login [post]
func (h *UserHandlers) Login(c *fiber.Ctx) error {
	var req service.LoginRequest

	// Parse request body
	if err := c.BodyParser(&req); err != nil {
		log.WithError(err).Warn("Failed to parse login request")
		return appErrors.NewBadRequestError("Invalid JSON format")
	}

	// Login
	resp, err := h.service.Login(c.Context(), req)
	if err != nil {
		log.WithFields(logrus.Fields{
			"email": req.Email,
		}).WithError(err).Warn("Login failed")
		return appErrors.NewBadRequestError(err.Error())
	}

	log.WithField("email", req.Email).Info("User logged in successfully")

	// Set cookie
	c.Cookie(&fiber.Cookie{
		Name:     "accessToken",
		Value:    resp.Token,
		HTTPOnly: true,
		Secure:   false, // Set to true in production with HTTPS
		SameSite: "Lax",
		MaxAge:   86400, // 24 hours
	})

	return response.SendSuccess(c, resp, "Login successful", fiber.StatusOK)
}

// Logout handles user logout
// @Summary User logout
// @Description Clears authentication cookies
// @Tags Users
// @Produce json
// @Success 200 {object} response.SuccessResponse "Logout successful"
// @Router /auth/logout [post]
func (h *UserHandlers) Logout(c *fiber.Ctx) error {
	// Clear cookie
	c.Cookie(&fiber.Cookie{
		Name:     "accessToken",
		Value:    "",
		HTTPOnly: true,
		Secure:   false,
		SameSite: "Lax",
		MaxAge:   -1, // Expire immediately
	})

	log.Info("User logged out")
	return response.SendSuccess(c, nil, "Logout successful", fiber.StatusOK)
}

// GetProfile handles getting user profile
// @Summary Get user profile
// @Description Returns current user profile
// @Tags Users
// @Produce json
// @Security BearerAuth
// @Success 200 {object} response.SuccessResponse{data=service.UserProfile} "Profile retrieved"
// @Failure 401 {object} response.ErrorResponse "Unauthorized"
// @Router /auth/profile [get]
func (h *UserHandlers) GetProfile(c *fiber.Ctx) error {
	// Get user from context (set by JWT middleware)
	user := c.Locals("user").(*service.UserProfile)

	return response.SendSuccess(c, user, "Profile retrieved", fiber.StatusOK)
}