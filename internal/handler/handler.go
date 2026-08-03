package handler

import (
	"bb/internal/service"

	"github.com/labstack/echo/v5"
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
