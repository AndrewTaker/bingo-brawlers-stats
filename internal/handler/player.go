package handler

import (
	"bb/internal/service"
	"net/http"

	"github.com/labstack/echo/v5"
)

type CreatePlayerRequest struct {
	Name      string  `json:"name"`
	TwitchUrl *string `json:"twitch_url"`
	Country   *string `json:"country"`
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

// func (h *Handler) GetAllPlayers(c *echo.Context) error {
// 	players, err := h.s.GetAllPlayers(c.Request().Context())
// 	if err != nil {
// 		return c.JSON(http.StatusBadRequest, err)
// 	}
//
// 	return c.JSON(http.StatusOK, players)
// }

// func (h *Handler) CreateMatch(c *echo.Context) error {
// 	var params CreateMatchRequest
// 	if err := c.Bind(&params); err != nil {
// 		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
// 	}
//
// 	if err := h.s.CreateMatch(c.Request().Context(), params); err != nil {
// 		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
// 	}
//
// 	return c.NoContent(200)
// }

// func (h *Handler) GetAllSquares(c *echo.Context) error {
// 	type PaginatedResponse struct {
// 		Data       []DBSquare `json:"data"`
// 		Page       int        `json:"page"`
// 		Limit      int        `json:"limit"`
// 		TotalRows  int        `json:"total_rows"`
// 		TotalPages int        `json:"total_pages"`
// 	}
//
// 	page, _ := strconv.Atoi(c.QueryParam("page"))
// 	if page < 1 {
// 		page = 1
// 	}
//
// 	limit, _ := strconv.Atoi(c.QueryParam("limit"))
// 	if limit < 1 || limit > 100 {
// 		limit = 10
// 	}
//
// 	totalRows, err := h.s.CountSquares(c.Request().Context())
// 	if err != nil {
// 		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Error counting square rows"})
// 	}
//
// 	offset := (page - 1) * limit
//
// 	squares, err := h.s.GetAllSquares(c.Request().Context(), limit, offset)
// 	if err != nil {
// 		return c.JSON(http.StatusBadRequest, err)
// 	}
//
// 	totalPages := int(math.Ceil(float64(totalRows) / float64(limit)))
//
// 	return c.JSON(http.StatusOK, PaginatedResponse{
// 		Data:       squares,
// 		Page:       page,
// 		Limit:      limit,
// 		TotalRows:  totalRows,
// 		TotalPages: totalPages,
// 	})
// }

// func (h *Handler) GetAllMatches(c *echo.Context) error {
// 	type PaginatedResponse struct {
// 		Data       []DBMatchJoin `json:"data"`
// 		Page       int           `json:"page"`
// 		Limit      int           `json:"limit"`
// 		TotalRows  int           `json:"total_rows"`
// 		TotalPages int           `json:"total_pages"`
// 	}
//
// 	page, _ := strconv.Atoi(c.QueryParam("page"))
// 	if page < 1 {
// 		page = 1
// 	}
//
// 	limit, _ := strconv.Atoi(c.QueryParam("limit"))
// 	if limit < 1 || limit > 100 {
// 		limit = 10
// 	}
//
// 	totalRows, err := h.s.CountMatches(c.Request().Context())
// 	if err != nil {
// 		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Error counting square rows"})
// 	}
//
// 	offset := (page - 1) * limit
//
// 	matches, err := h.s.GetMatchesJoined(c.Request().Context(), limit, offset)
// 	if err != nil {
// 		return c.JSON(http.StatusBadRequest, err)
// 	}
//
// 	totalPages := int(math.Ceil(float64(totalRows) / float64(limit)))
//
// 	return c.JSON(http.StatusOK, PaginatedResponse{
// 		Data:       matches,
// 		Page:       page,
// 		Limit:      limit,
// 		TotalRows:  totalRows,
// 		TotalPages: totalPages,
// 	})
// }
