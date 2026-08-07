package handler

import (
	"bb/internal/store"
	"errors"
	"net/http"

	"github.com/labstack/echo/v5"
)

type CreateSeasonRequest struct {
	Number int64 `json:"number"`
}

type UpdateSeasonRequest struct {
	Number *int64 `json:"number"`
}

type SeasonDetailResponse struct {
	ID     int64 `json:"id"`
	Number int64 `json:"number"`
}

func (h *Handler) CreateSeason(c *echo.Context) error {
	var req CreateSeasonRequest

	if err := c.Bind(&req); err != nil {
		return ErrResponse(c, http.StatusBadRequest, err.Error())
	}

	id, err := h.s.CreateSeason(c.Request().Context(), req.Number)
	if err != nil {
		return ErrResponse(c, http.StatusBadRequest, err.Error())
	}

	return c.JSON(http.StatusCreated, map[string]any{"id": id})
}

func (h *Handler) GetSeason(c *echo.Context) error {
	id, err := echo.PathParam[int64](c, "id")
	if err != nil {
		return ErrResponse(c, http.StatusBadRequest, "invalid season id")
	}

	season, err := h.s.GetSeason(c.Request().Context(), id)
	if err != nil {
		switch {
		case errors.Is(err, store.ErrNotFound):
			return ErrResponse(c, http.StatusNotFound, store.ErrNotFound.Error())
		default:
			c.Logger().Error("failed to get season", "error", err)
			return ErrResponse(c, http.StatusInternalServerError, store.ErrInternalServerError.Error())
		}
	}

	return c.JSON(http.StatusOK, SeasonDetailResponse{
		ID:     season.ID,
		Number: season.Number,
	})
}

func (h *Handler) GetAllSeasons(c *echo.Context) error {
	page, limit := parsePagination(c)
	offset := (page - 1) * limit

	seasons, total, err := h.s.GetAllSeasons(c.Request().Context(), limit, offset)
	if err != nil {
		c.Logger().Error("failed to get seasons", "error", err)
		return ErrResponse(c, http.StatusInternalServerError, store.ErrInternalServerError.Error())
	}

	dto := make([]SeasonDetailResponse, 0, len(seasons))
	for _, p := range seasons {
		dto = append(dto, SeasonDetailResponse{
			ID:     p.ID,
			Number: p.Number,
		})
	}

	return c.JSON(http.StatusOK, PageResponse[SeasonDetailResponse]{
		Data:       dto,
		Page:       page,
		Limit:      limit,
		TotalRows:  total,
		TotalPages: totalPages(total, limit),
	})
}

func (h *Handler) UpdateSeason(c *echo.Context) error {
	id, err := echo.PathParam[int64](c, "id")
	if err != nil {
		return ErrResponse(c, http.StatusBadRequest, "invalid season id")
	}

	var req UpdateSeasonRequest
	if err := c.Bind(&req); err != nil {
		return ErrResponse(c, http.StatusBadRequest, ErrInvalidFormat.Error())
	}

	if req.Number == nil {
		return ErrResponse(c, http.StatusBadRequest, "bad season number or null season number")
	}

	season, err := h.s.UpdateSeason(c.Request().Context(), id, *req.Number)
	if err != nil {
		switch {
		case errors.Is(err, store.ErrNotFound):
			return ErrResponse(c, http.StatusNotFound, store.ErrNotFound.Error())
		default:
			c.Logger().Error("failed to update season", "error", err)
			return ErrResponse(c, http.StatusInternalServerError, store.ErrInternalServerError.Error())
		}
	}

	return c.JSON(http.StatusOK, SeasonDetailResponse{
		ID:     season.ID,
		Number: season.Number,
	})
}

func (h *Handler) DeleteSeason(c *echo.Context) error {
	id, err := echo.PathParam[int64](c, "id")
	if err != nil {
		return ErrResponse(c, http.StatusBadRequest, "invalid season id")
	}

	if err := h.s.DeleteSeason(c.Request().Context(), id); err != nil {
		switch {
		case errors.Is(err, store.ErrNotFound):
			return ErrResponse(c, http.StatusNotFound, store.ErrNotFound.Error())
		default:
			c.Logger().Error("failed to delete season", "error", err)
			return ErrResponse(c, http.StatusInternalServerError, store.ErrInternalServerError.Error())
		}
	}

	return c.NoContent(http.StatusNoContent)
}
