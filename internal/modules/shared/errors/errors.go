package errors

import "net/http"

// AppError represents a custom application error
type AppError struct {
	Message string
	Code    int
	Type    string
}

func (e AppError) Error() string {
	return e.Message
}

// NewNotFoundError creates a new not found error
func NewNotFoundError(message string) AppError {
	return AppError{
		Message: message,
		Code:    http.StatusNotFound,
		Type:    "Not Found",
	}
}

// NewValidationError creates a new validation error
func NewValidationError(message string) AppError {
	return AppError{
		Message: message,
		Code:    http.StatusBadRequest,
		Type:    "Validation Error",
	}
}

// NewConflictError creates a new conflict error
func NewConflictError(message string) AppError {
	return AppError{
		Message: message,
		Code:    http.StatusConflict,
		Type:    "Conflict",
	}
}

// NewInternalServerError creates a new internal server error
func NewInternalServerError(message string) AppError {
	return AppError{
		Message: message,
		Code:    http.StatusInternalServerError,
		Type:    "Internal Server Error",
	}
}

// NewBadRequestError creates a new bad request error
func NewBadRequestError(message string) AppError {
	return AppError{
		Message: message,
		Code:    http.StatusBadRequest,
		Type:    "Bad Request",
	}
}

// IsAppError checks if an error is an AppError
func IsAppError(err error) (AppError, bool) {
	if appErr, ok := err.(AppError); ok {
		return appErr, true
	}
	return AppError{}, false
}