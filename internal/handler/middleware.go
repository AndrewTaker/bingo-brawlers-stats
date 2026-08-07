package handler

import (
	"bb/internal/store"
	"net/http"
	"strings"

	"github.com/labstack/echo/v5"
)

const userContextKey = "user"

// currentUser returns the authenticated user stored by AuthMiddleware, or nil.
func currentUser(c *echo.Context) *store.User {
	user, _ := c.Get(userContextKey).(*store.User)
	return user
}

func bearerToken(c *echo.Context) string {
	header := c.Request().Header.Get("Authorization")
	const prefix = "Bearer "

	if len(header) > len(prefix) && strings.EqualFold(header[:len(prefix)], prefix) {
		return header[len(prefix):]
	}

	return ""
}

// AuthMiddleware keeps GET/HEAD/OPTIONS requests public, except the user
// endpoints, and requires a valid PASETO bearer token for everything else.
func (h *Handler) AuthMiddleware(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c *echo.Context) error {
		path := c.Path()
		method := c.Request().Method

		if path == "/api/v1/auth/login" {
			return next(c)
		}

		if method == http.MethodGet || method == http.MethodHead || method == http.MethodOptions {
			if !strings.HasPrefix(path, "/api/v1/users") {
				return next(c)
			}
		}

		token := bearerToken(c)
		if token == "" {
			c.Logger().Warn("unauthorized request: missing bearer token")
			return ErrResponse(c, http.StatusUnauthorized, "unauthorized")
		}

		claims, err := h.auth.Verify(token)
		if err != nil {
			c.Logger().Warn("unauthorized request: invalid bearer token")
			return ErrResponse(c, http.StatusUnauthorized, "unauthorized")
		}

		user, err := h.s.GetUserByID(c.Request().Context(), claims.UserID)
		if err != nil {
			c.Logger().Warn("unauthorized request: user not found", "user_id", claims.UserID)
			return ErrResponse(c, http.StatusUnauthorized, "unauthorized")
		}

		c.Set(userContextKey, user)

		return next(c)
	}
}
