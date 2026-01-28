package response

import (
	"net/http"

	"github.com/gofiber/fiber/v2"
)

// ErrorResponse represents an error response
type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message"`
	Code    int    `json:"code"`
}

// SuccessResponse represents a success response
type SuccessResponse struct {
	Data    interface{} `json:"data"`
	Message string      `json:"message"`
}

// SendError sends a standardized JSON error response
func SendError(c *fiber.Ctx, message string, statusCode int) error {
	return c.Status(statusCode).JSON(ErrorResponse{
		Error:   http.StatusText(statusCode),
		Message: message,
		Code:    statusCode,
	})
}

// SendSuccess sends a standardized JSON success response
func SendSuccess(c *fiber.Ctx, data interface{}, message string, statusCode int) error {
	return c.Status(statusCode).JSON(SuccessResponse{
		Data:    data,
		Message: message,
	})
}