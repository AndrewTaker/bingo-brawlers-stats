package handler

import (
	"bb/internal/service"
	"errors"

	"github.com/labstack/echo/v5"
)

var (
	ErrInvalidFormat = errors.New("invalid request body format")
)

type ErrorMessage struct {
	Error string `json:"error"`
}

type Handler struct {
	s *service.Service
}

func NewHandler(service *service.Service) *Handler {
	return &Handler{s: service}
}

func ErrResponse(c *echo.Context, code int, message string) error {
	c.Response().Header().Add("Content-type", "application/json")
	return c.JSON(code, ErrorMessage{Error: message})
}

// dereference to default type value
func Deref[T any](ptr *T) T {
	if ptr == nil {
		var zero T
		return zero
	}
	return *ptr
}
