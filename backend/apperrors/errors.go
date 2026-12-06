package apperrors

import (
	"errors"
	"fmt"
	"net/http"
)

// AppError is the only error type handlers expose to clients. Internal errors
// (database failures, etc.) are logged by the handler and converted to a
// generic HTTP 500 response so implementation details never leak.
type AppError struct {
	Status  int
	Code    string
	Message string
	Details any
}

func (e *AppError) Error() string {
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

func New(status int, code, message string, details any) *AppError {
	return &AppError{Status: status, Code: code, Message: message, Details: details}
}

func BadRequest(message string, details ...any) *AppError {
	return New(http.StatusBadRequest, "bad_request", message, first(details))
}

func Unauthorized(message string) *AppError {
	return New(http.StatusUnauthorized, "unauthorized", message, nil)
}

func Forbidden(message string, details ...any) *AppError {
	return New(http.StatusForbidden, "forbidden", message, first(details))
}

func NotFound(message string) *AppError {
	return New(http.StatusNotFound, "not_found", message, nil)
}

func Conflict(message string, details ...any) *AppError {
	return New(http.StatusConflict, "conflict", message, first(details))
}

func Internal(message string) *AppError {
	if message == "" {
		message = "An unexpected error occurred"
	}
	return New(http.StatusInternalServerError, "internal_error", message, nil)
}

func As(err error) (*AppError, bool) {
	var appErr *AppError
	if errors.As(err, &appErr) {
		return appErr, true
	}
	return nil, false
}

func first(details []any) any {
	if len(details) > 0 {
		return details[0]
	}
	return nil
}
