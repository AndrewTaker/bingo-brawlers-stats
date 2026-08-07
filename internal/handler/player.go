package handler

import (
	"bb/internal/service"
	"bb/internal/store"
	"errors"
	"net/http"

	"github.com/labstack/echo/v5"
)

type CreatePlayerRequest struct {
	Name      string  `json:"name"`
	TwitchUrl *string `json:"twitch_url"`
	Country   *string `json:"country"`
}

type UpdatePlayerRequest struct {
	Name      *string `json:"name"`
	TwitchUrl *string `json:"twitch_url"`
	Country   *string `json:"country"`
}

type PlayerDetailResponse struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	TwitchUrl string `json:"twitch_url"`
	Country   string `json:"country"`
}

func (h *Handler) CreatePlayer(c *echo.Context) error {
	var req CreatePlayerRequest

	if err := c.Bind(&req); err != nil {
		return ErrResponse(c, http.StatusBadRequest, err.Error())
	}

	id, err := h.s.CreatePlayer(c.Request().Context(), service.CreatePlayerParams{
		Name:      req.Name,
		TwitchUrl: req.TwitchUrl,
		Country:   req.Country,
	})
	if err != nil {
		return ErrResponse(c, http.StatusBadRequest, err.Error())
	}

	return c.JSON(http.StatusCreated, map[string]any{"id": id})
}

func (h *Handler) GetPlayer(c *echo.Context) error {
	id, err := echo.PathParam[int64](c, "id")
	if err != nil {
		return ErrResponse(c, http.StatusBadRequest, "invalid player id")
	}

	player, err := h.s.GetPlayer(c.Request().Context(), id)
	if err != nil {
		switch {
		case errors.Is(err, store.ErrNotFound):
			return ErrResponse(c, http.StatusNotFound, store.ErrNotFound.Error())
		default:
			c.Logger().Error("failed to get player", "error", err)
			return ErrResponse(c, http.StatusInternalServerError, store.ErrInternalServerError.Error())
		}
	}

	return c.JSON(http.StatusOK, PlayerDetailResponse{
		ID:        player.ID,
		Name:      player.Name,
		Country:   Deref(player.Country),
		TwitchUrl: Deref(player.TwitchUrl),
	})
}

func (h *Handler) GetAllPlayers(c *echo.Context) error {
	page, limit := parsePagination(c)
	offset := (page - 1) * limit

	players, total, err := h.s.GetAllPlayers(c.Request().Context(), limit, offset)
	if err != nil {
		c.Logger().Error("failed to get players", "error", err)
		return ErrResponse(c, http.StatusInternalServerError, store.ErrInternalServerError.Error())
	}

	dto := make([]PlayerDetailResponse, 0, len(players))
	for _, p := range players {
		dto = append(dto, PlayerDetailResponse{
			ID:        p.ID,
			Name:      p.Name,
			Country:   Deref(p.Country),
			TwitchUrl: Deref(p.TwitchUrl),
		})
	}

	return c.JSON(http.StatusOK, PageResponse[PlayerDetailResponse]{
		Data:       dto,
		Page:       page,
		Limit:      limit,
		TotalRows:  total,
		TotalPages: totalPages(total, limit),
	})
}

func (h *Handler) UpdatePlayer(c *echo.Context) error {
	id, err := echo.PathParam[int64](c, "id")
	if err != nil {
		return ErrResponse(c, http.StatusBadRequest, "invalid player id")
	}

	var req UpdatePlayerRequest
	if err := c.Bind(&req); err != nil {
		return ErrResponse(c, http.StatusBadRequest, ErrInvalidFormat.Error())
	}

	player, err := h.s.UpdatePlayer(c.Request().Context(), service.UpdatePlayerParams{
		ID:        id,
		Name:      req.Name,
		TwitchUrl: req.TwitchUrl,
		Country:   req.Country,
	})
	if err != nil {
		switch {
		case errors.Is(err, store.ErrNotFound):
			return ErrResponse(c, http.StatusNotFound, store.ErrNotFound.Error())
		default:
			c.Logger().Error("failed to update player", "error", err)
			return ErrResponse(c, http.StatusInternalServerError, store.ErrInternalServerError.Error())
		}
	}

	return c.JSON(http.StatusOK, PlayerDetailResponse{
		ID:        player.ID,
		Name:      player.Name,
		TwitchUrl: Deref(player.TwitchUrl),
		Country:   Deref(player.Country),
	})
}

func (h *Handler) DeletePlayer(c *echo.Context) error {
	id, err := echo.PathParam[int64](c, "id")
	if err != nil {
		return ErrResponse(c, http.StatusBadRequest, "invalid player id")
	}

	if err := h.s.DeletePlayer(c.Request().Context(), id); err != nil {
		switch {
		case errors.Is(err, store.ErrNotFound):
			return ErrResponse(c, http.StatusNotFound, store.ErrNotFound.Error())
		default:
			c.Logger().Error("failed to delete player", "error", err)
			return ErrResponse(c, http.StatusInternalServerError, store.ErrInternalServerError.Error())
		}
	}

	return c.NoContent(http.StatusNoContent)
}
