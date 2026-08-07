package handler

import (
	"bb/internal/service"
	"bb/internal/store"
	"errors"
	"net/http"

	"github.com/labstack/echo/v5"
)

type CreateSquareRequest struct {
	Name     string `json:"name"`
	GameType string `json:"game_type"`
}

type UpdateSquareRequest struct {
	Name     *string `json:"name"`
	GameType *string `json:"game_type"`
}

type SquareDetailResponse struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	GameType string `json:"game_type"`
}

func (h *Handler) CreateSquare(c *echo.Context) error {
	var req CreateSquareRequest

	if err := c.Bind(&req); err != nil {
		return ErrResponse(c, http.StatusBadRequest, err.Error())
	}

	id, err := h.s.CreateSquare(c.Request().Context(), service.CreateSquareParams{
		Name:     req.Name,
		GameType: req.GameType,
	})
	if err != nil {
		return ErrResponse(c, http.StatusBadRequest, err.Error())
	}

	return c.JSON(http.StatusCreated, map[string]any{"id": id})
}

func (h *Handler) GetSquare(c *echo.Context) error {
	id, err := echo.PathParam[int64](c, "id")
	if err != nil {
		return ErrResponse(c, http.StatusBadRequest, "invalid square id")
	}

	square, err := h.s.GetSquare(c.Request().Context(), id)
	if err != nil {
		switch {
		case errors.Is(err, store.ErrNotFound):
			return ErrResponse(c, http.StatusNotFound, store.ErrNotFound.Error())
		default:
			c.Logger().Error("failed to get square", "error", err)
			return ErrResponse(c, http.StatusInternalServerError, store.ErrInternalServerError.Error())
		}
	}

	return c.JSON(http.StatusOK, SquareDetailResponse{
		ID:       square.ID,
		Name:     square.Name,
		GameType: square.GameType,
	})
}

func (h *Handler) GetAllSquares(c *echo.Context) error {
	page, limit := parsePagination(c)
	offset := (page - 1) * limit

	squares, total, err := h.s.GetAllSquares(c.Request().Context(), limit, offset)
	if err != nil {
		c.Logger().Error("failed to get squares", "error", err)
		return ErrResponse(c, http.StatusInternalServerError, store.ErrInternalServerError.Error())
	}

	dto := make([]SquareDetailResponse, 0, len(squares))
	for _, sq := range squares {
		dto = append(dto, SquareDetailResponse{
			ID:       sq.ID,
			Name:     sq.Name,
			GameType: sq.GameType,
		})
	}

	return c.JSON(http.StatusOK, PageResponse[SquareDetailResponse]{
		Data:       dto,
		Page:       page,
		Limit:      limit,
		TotalRows:  total,
		TotalPages: totalPages(total, limit),
	})
}

func (h *Handler) UpdateSquare(c *echo.Context) error {
	id, err := echo.PathParam[int64](c, "id")
	if err != nil {
		return ErrResponse(c, http.StatusBadRequest, "invalid square id")
	}

	var req UpdateSquareRequest
	if err := c.Bind(&req); err != nil {
		return ErrResponse(c, http.StatusBadRequest, ErrInvalidFormat.Error())
	}

	square, err := h.s.UpdateSquare(c.Request().Context(), service.UpdateSquareParams{
		ID:       id,
		Name:     req.Name,
		GameType: req.GameType,
	})
	if err != nil {
		c.Logger().Error("failed to update square", "error", err)
		return ErrResponse(c, http.StatusInternalServerError, store.ErrInternalServerError.Error())
	}

	return c.JSON(http.StatusOK, SquareDetailResponse{
		ID:       square.ID,
		Name:     square.Name,
		GameType: square.GameType,
	})
}

func (h *Handler) DeleteSquare(c *echo.Context) error {
	id, err := echo.PathParam[int64](c, "id")
	if err != nil {
		return ErrResponse(c, http.StatusBadRequest, "invalid square id")
	}

	if err := h.s.DeleteSquare(c.Request().Context(), id); err != nil {
		c.Logger().Error("failed to delete square", "error", err)
		return ErrResponse(c, http.StatusInternalServerError, store.ErrInternalServerError.Error())
	}

	return c.NoContent(http.StatusNoContent)
}
