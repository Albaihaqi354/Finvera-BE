package apperrors

import "net/http"

type AppError struct {
	Code    int
	Message string
}

func (e *AppError) Error() string {
	return e.Message
}

func NewNotFound(msg string) error {
	if msg == "" {
		msg = "resource not found"
	}
	return &AppError{
		Code:    http.StatusNotFound,
		Message: msg,
	}
}

func NewUnauthorized(msg string) error {
	if msg == "" {
		msg = "unauthorized access"
	}
	return &AppError{
		Code:    http.StatusUnauthorized, // HTTP 401
		Message: msg,
	}
}

func NewForbidden(msg string) error {
	if msg == "" {
		msg = "forbidden access"
	}
	return &AppError{
		Code:    http.StatusForbidden, // HTTP 403
		Message: msg,
	}
}

func NewBadRequest(msg string) error {
	if msg == "" {
		msg = "bad request"
	}
	return &AppError{
		Code:    http.StatusBadRequest,
		Message: msg,
	}
}

func NewInternal(msg string) error {
	if msg == "" {
		msg = "internal server error"
	}
	return &AppError{
		Code:    http.StatusInternalServerError,
		Message: msg,
	}
}
