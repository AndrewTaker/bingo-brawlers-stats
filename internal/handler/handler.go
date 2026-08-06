package handler

import (
	"bb/internal/auth"
	"bb/internal/service"
	"errors"
	"strconv"

	"github.com/labstack/echo/v5"
)

const (
	defaultPageSize = 20
	maxPageSize     = 100
)

var (
	ErrInvalidFormat = errors.New("invalid request body format")
)

type ErrorMessage struct {
	Error string `json:"error"`
}

type Handler struct {
	s    *service.Service
	auth *auth.Manager
}

func NewHandler(s *service.Service, a *auth.Manager) *Handler {
	return &Handler{s: s, auth: a}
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

type PageResponse[T any] struct {
	Data       []T `json:"data"`
	Page       int `json:"page"`
	Limit      int `json:"limit"`
	TotalRows  int `json:"total_rows"`
	TotalPages int `json:"total_pages"`
}

func parsePagination(c *echo.Context) (page, limit int) {
	page, _ = strconv.Atoi(c.QueryParam("page"))
	if page < 1 {
		page = 1
	}

	limit, _ = strconv.Atoi(c.QueryParam("limit"))
	if limit < 1 || limit > maxPageSize {
		limit = defaultPageSize
	}

	return page, limit
}

func totalPages(totalRows, limit int) int {
	if totalRows == 0 {
		return 0
	}
	return (totalRows + limit - 1) / limit
}
