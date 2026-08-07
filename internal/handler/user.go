package handler

import (
	"bb/internal/service"
	"bb/internal/store"
	"errors"
	"net/http"
	"strings"

	"github.com/labstack/echo/v5"
)

type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type UserResponse struct {
	ID          int64  `json:"id"`
	Username    string `json:"username"`
	IsSuperuser bool   `json:"is_superuser"`
	CreatedAt   string `json:"created_at"`
}

type LoginResponse struct {
	Token string       `json:"token"`
	User  UserResponse `json:"user"`
}

func userDTO(u *store.User) UserResponse {
	return UserResponse{
		ID:          u.ID,
		Username:    u.Username,
		IsSuperuser: u.IsSuperuser,
		CreatedAt:   u.CreatedAt,
	}
}

func (h *Handler) Login(c *echo.Context) error {
	var req LoginRequest

	if err := c.Bind(&req); err != nil {
		return ErrResponse(c, http.StatusBadRequest, ErrInvalidFormat.Error())
	}

	if strings.TrimSpace(req.Username) == "" || req.Password == "" {
		return ErrResponse(c, http.StatusBadRequest, "username and password are required")
	}

	user, err := h.s.LoginUser(c.Request().Context(), req.Username, req.Password)
	if err != nil {
		c.Logger().Warn("login failed", "username", req.Username)
		return ErrResponse(c, http.StatusUnauthorized, err.Error())
	}

	token, err := h.auth.Issue(user.ID, user.Username, user.IsSuperuser)
	if err != nil {
		c.Logger().Error("failed to issue token", "error", err)
		return ErrResponse(c, http.StatusInternalServerError, store.ErrInternalServerError.Error())
	}

	return c.JSON(http.StatusOK, LoginResponse{Token: token, User: userDTO(user)})
}

type CreateUserRequest struct {
	Username    string `json:"username"`
	Password    string `json:"password"`
	IsSuperuser *bool  `json:"is_superuser"`
}

func (h *Handler) CreateUser(c *echo.Context) error {
	user := currentUser(c)
	if user == nil || !user.IsSuperuser {
		return ErrResponse(c, http.StatusForbidden, "forbidden")
	}

	var req CreateUserRequest
	if err := c.Bind(&req); err != nil {
		return ErrResponse(c, http.StatusBadRequest, ErrInvalidFormat.Error())
	}

	isSuperuser := false
	if req.IsSuperuser != nil {
		isSuperuser = *req.IsSuperuser
	}

	created, err := h.s.CreateUser(c.Request().Context(), service.CreateUserParams{
		Username:    req.Username,
		Password:    req.Password,
		IsSuperuser: isSuperuser,
	})
	if err != nil {
		if errors.Is(err, store.ErrUsernameTaken) {
			return ErrResponse(c, http.StatusBadRequest, err.Error())
		}
		c.Logger().Error("failed to create user", "error", err)
		return ErrResponse(c, http.StatusInternalServerError, store.ErrInternalServerError.Error())
	}

	return c.JSON(http.StatusCreated, userDTO(created))
}

func (h *Handler) GetAllUsers(c *echo.Context) error {
	user := currentUser(c)
	if user == nil || !user.IsSuperuser {
		return ErrResponse(c, http.StatusForbidden, "forbidden")
	}

	users, err := h.s.GetAllUsers(c.Request().Context())
	if err != nil {
		c.Logger().Error("failed to list users", "error", err)
		return ErrResponse(c, http.StatusInternalServerError, store.ErrInternalServerError.Error())
	}

	dtos := make([]UserResponse, 0, len(users))
	for _, u := range users {
		dtos = append(dtos, userDTO(&u))
	}

	return c.JSON(http.StatusOK, map[string]any{"data": dtos})
}

func (h *Handler) GetMe(c *echo.Context) error {
	user := currentUser(c)
	if user == nil {
		return ErrResponse(c, http.StatusUnauthorized, "unauthorized")
	}

	return c.JSON(http.StatusOK, userDTO(user))
}
