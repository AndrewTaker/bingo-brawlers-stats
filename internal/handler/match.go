package handler

import (
	"bb/internal/service"
	"bb/internal/store"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/labstack/echo/v5"
)

type CreateMatchRequest struct {
	PlayerOneID  int64   `json:"player_one_id"`
	PlayerTwoID  int64   `json:"player_two_id"`
	WinnerID     *int64  `json:"winner_id"`
	SeasonID     int64   `json:"season_id"`
	PlayedAt     *string `json:"played_at"`
	WinCondition string  `json:"win_condition"`
	GameType     string  `json:"game_type"`
	Duration     int     `json:"duration"`
}

// NullableInt64 distinguishes an explicitly-provided NULL from an omitted
// field during JSON unmarshalling.
type NullableInt64 struct {
	Value int64
	Set   bool
}

func (n *NullableInt64) UnmarshalJSON(b []byte) error {
	n.Set = true
	if string(b) == "null" {
		return nil
	}
	var v int64
	if err := json.Unmarshal(b, &v); err != nil {
		return err
	}
	n.Value = v
	return nil
}

type UpdateMatchRequest struct {
	PlayerOneID  *int64        `json:"player_one_id"`
	PlayerTwoID  *int64        `json:"player_two_id"`
	WinnerID     NullableInt64 `json:"winner_id"`
	SeasonID     *int64        `json:"season_id"`
	PlayedAt     *string       `json:"played_at"`
	WinCondition *string       `json:"win_condition"`
	GameType     *string       `json:"game_type"`
	Duration     *int          `json:"duration"`
}

type MatchPlayerResponse struct {
	ID     int64  `json:"id"`
	Name   string `json:"name"`
	Points int    `json:"points"`
}

type MatchWinnerResponse struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type MatchSeasonResponse struct {
	ID     int64 `json:"id"`
	Number int64 `json:"number"`
}

type MatchDetailResponse struct {
	ID           int64                `json:"id"`
	PlayedAt     string               `json:"played_at"`
	WinCondition string               `json:"win_condition"`
	GameType     string               `json:"game_type"`
	Duration     int                  `json:"duration"`
	PlayerOne    MatchPlayerResponse  `json:"player_one"`
	PlayerTwo    MatchPlayerResponse  `json:"player_two"`
	Winner       *MatchWinnerResponse `json:"winner"`
	Season       MatchSeasonResponse  `json:"season"`
}

func toMatchDetail(m store.MatchJoin) MatchDetailResponse {
	resp := MatchDetailResponse{
		ID:           m.ID,
		PlayedAt:     m.PlayedAt.Format("2006-01-02"),
		WinCondition: m.WinCondition,
		GameType:     m.GameType,
		Duration:     m.Duration,
		PlayerOne: MatchPlayerResponse{
			ID:     m.PlayerOne.ID,
			Name:   m.PlayerOne.Name,
			Points: m.PlayerOne.Points,
		},
		PlayerTwo: MatchPlayerResponse{
			ID:     m.PlayerTwo.ID,
			Name:   m.PlayerTwo.Name,
			Points: m.PlayerTwo.Points,
		},
		Season: MatchSeasonResponse{
			ID:     m.Season.ID,
			Number: m.Season.Number,
		},
	}

	if m.WinnerID != nil && m.WinnerName != nil {
		resp.Winner = &MatchWinnerResponse{
			ID:   *m.WinnerID,
			Name: *m.WinnerName,
		}
	}

	return resp
}

func (h *Handler) CreateMatch(c *echo.Context) error {
	var req CreateMatchRequest

	if err := c.Bind(&req); err != nil {
		return ErrResponse(c, http.StatusBadRequest, err.Error())
	}

	id, err := h.s.CreateMatch(c.Request().Context(), service.CreateMatchParams{
		PlayerOneID:  req.PlayerOneID,
		PlayerTwoID:  req.PlayerTwoID,
		WinnerID:     req.WinnerID,
		SeasonID:     req.SeasonID,
		PlayedAt:     req.PlayedAt,
		WinCondition: req.WinCondition,
		GameType:     req.GameType,
		Duration:     req.Duration,
	})
	if err != nil {
		return ErrResponse(c, http.StatusBadRequest, err.Error())
	}

	return c.JSON(http.StatusCreated, map[string]any{"id": id})
}

func (h *Handler) GetMatch(c *echo.Context) error {
	id, err := echo.PathParam[int64](c, "id")
	if err != nil {
		return ErrResponse(c, http.StatusBadRequest, "invalid match id")
	}

	match, err := h.s.GetMatch(c.Request().Context(), id)
	if err != nil {
		switch {
		case errors.Is(err, store.ErrNotFound):
			return ErrResponse(c, http.StatusNotFound, store.ErrNotFound.Error())
		default:
			c.Logger().Error("failed to get match", "error", err)
			return ErrResponse(c, http.StatusInternalServerError, store.ErrInternalServerError.Error())
		}
	}

	return c.JSON(http.StatusOK, toMatchDetail(*match))
}

func (h *Handler) GetAllMatches(c *echo.Context) error {
	page, limit := parsePagination(c)
	offset := (page - 1) * limit

	matches, total, err := h.s.GetAllMatches(c.Request().Context(), limit, offset)
	if err != nil {
		c.Logger().Error("failed to get matches", "error", err)
		return ErrResponse(c, http.StatusInternalServerError, store.ErrInternalServerError.Error())
	}

	dto := make([]MatchDetailResponse, 0, len(matches))
	for _, m := range matches {
		dto = append(dto, toMatchDetail(m))
	}

	return c.JSON(http.StatusOK, PageResponse[MatchDetailResponse]{
		Data:       dto,
		Page:       page,
		Limit:      limit,
		TotalRows:  total,
		TotalPages: totalPages(total, limit),
	})
}

func (h *Handler) UpdateMatch(c *echo.Context) error {
	id, err := echo.PathParam[int64](c, "id")
	if err != nil {
		return ErrResponse(c, http.StatusBadRequest, "invalid match id")
	}

	var req UpdateMatchRequest
	if err := c.Bind(&req); err != nil {
		return ErrResponse(c, http.StatusBadRequest, ErrInvalidFormat.Error())
	}

	var winnerID *int64
	if req.WinnerID.Value != 0 {
		winnerID = &req.WinnerID.Value
	}

	match, err := h.s.UpdateMatch(c.Request().Context(), service.UpdateMatchParams{
		ID:           id,
		PlayerOneID:  req.PlayerOneID,
		PlayerTwoID:  req.PlayerTwoID,
		WinnerID:     winnerID,
		WinnerSet:    req.WinnerID.Set,
		SeasonID:     req.SeasonID,
		PlayedAt:     req.PlayedAt,
		WinCondition: req.WinCondition,
		GameType:     req.GameType,
		Duration:     req.Duration,
	})
	if err != nil {
		switch {
		case errors.Is(err, store.ErrNotFound):
			return ErrResponse(c, http.StatusNotFound, store.ErrNotFound.Error())
		default:
			c.Logger().Error("failed to update match", "error", err)
			return ErrResponse(c, http.StatusBadRequest, err.Error())
		}
	}

	return c.JSON(http.StatusOK, toMatchDetail(*match))
}

func (h *Handler) DeleteMatch(c *echo.Context) error {
	id, err := echo.PathParam[int64](c, "id")
	if err != nil {
		return ErrResponse(c, http.StatusBadRequest, "invalid match id")
	}

	if err := h.s.DeleteMatch(c.Request().Context(), id); err != nil {
		switch {
		case errors.Is(err, store.ErrNotFound):
			return ErrResponse(c, http.StatusNotFound, store.ErrNotFound.Error())
		default:
			c.Logger().Error("failed to delete match", "error", err)
			return ErrResponse(c, http.StatusInternalServerError, store.ErrInternalServerError.Error())
		}
	}

	return c.NoContent(http.StatusNoContent)
}
