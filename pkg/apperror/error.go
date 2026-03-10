package apperror

import "fmt"

// Kode error standar
type ErrCode string

const (
	ErrCodeValidation   ErrCode = "VALIDATION_ERROR"
	ErrCodeNotFound     ErrCode = "NOT_FOUND"
	ErrCodeUnauthorized ErrCode = "UNAUTHORIZED"
	ErrCodeConflict     ErrCode = "CONFLICT"
	ErrCodeInternal     ErrCode = "INTERNAL_ERROR"
)

// AppError adalah custom error type kita
type AppError struct {
	Code       ErrCode  `json:"code"`
	Message    string   `json:"message"`
	Details    []string `json:"details,omitempty"` // omitempty = skip kalau nil
	StatusCode int      `json:"-"`
}

// Implement interface error
func (e *AppError) Error() string {
	return fmt.Sprintf("[%s] %s", e.Code, e.Message)
}

// Constructor functions — biar gampang bikinnya
func NewValidation(details ...string) *AppError {
	return &AppError{
		Code:       ErrCodeValidation,
		Message:    "validation failed",
		Details:    details,
		StatusCode: 400,
	}
}

func NewNotFound(resource string) *AppError {
	return &AppError{
		Code:       ErrCodeNotFound,
		Message:    fmt.Sprintf("%s not found", resource),
		StatusCode: 404,
	}
}

func NewUnauthorized(msg string) *AppError {
	return &AppError{
		Code:       ErrCodeUnauthorized,
		Message:    msg,
		StatusCode: 401,
	}
}

func NewConflict(msg string) *AppError {
	return &AppError{
		Code:       ErrCodeConflict,
		Message:    msg,
		StatusCode: 409,
	}
}

func NewInternal() *AppError {
	return &AppError{
		Code:       ErrCodeInternal,
		Message:    "internal server error",
		StatusCode: 500,
	}
}
