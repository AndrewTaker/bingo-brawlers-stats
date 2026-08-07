package handler

import (
	"bb/internal/service"
	"bb/internal/store"
	"errors"
	"net/http"
	"strconv"

	"github.com/labstack/echo/v5"
)

type CreateScoreRequest struct {
	MatchID   int64 `json:"match_id"`
	PlayerID  int64 `json:"player_id"`
	SquareID  int64 `json:"square_id"`
	Timestamp int   `json:"timestamp"`
}

type UpdateScoreRequest struct {
	PlayerID  *int64 `json:"player_id"`
	SquareID  *int64 `json:"square_id"`
	Timestamp *int   `json:"timestamp"`
}

type ScoreRefResponse struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type ScoreDetailResponse struct {
	ID        int64            `json:"id"`
	MatchID   int64            `json:"match_id"`
	Player    ScoreRefResponse `json:"player"`
	Square    ScoreRefResponse `json:"square"`
	Timestamp int              `json:"timestamp"`
}

func toScoreDetail(sc store.ScoreJoin) ScoreDetailResponse {
	return ScoreDetailResponse{
		ID:      sc.ID,
		MatchID: sc.MatchID,
		Player: ScoreRefResponse{
			ID:   sc.Player.ID,
			Name: sc.Player.Name,
		},
		Square: ScoreRefResponse{
			ID:   sc.Square.ID,
			Name: sc.Square.Name,
		},
		Timestamp: sc.Timestamp,
	}
}

func (h *Handler) CreateScore(c *echo.Context) error {
	var req CreateScoreRequest

	if err := c.Bind(&req); err != nil {
		return ErrResponse(c, http.StatusBadRequest, err.Error())
	}

	id, err := h.s.CreateScore(c.Request().Context(), service.CreateScoreParams{
		MatchID:   req.MatchID,
		PlayerID:  req.PlayerID,
		SquareID:  req.SquareID,
		Timestamp: req.Timestamp,
	})
	if err != nil {
		return ErrResponse(c, http.StatusBadRequest, err.Error())
	}

	return c.JSON(http.StatusCreated, map[string]any{"id": id})
}

func (h *Handler) GetScore(c *echo.Context) error {
	id, err := echo.PathParam[int64](c, "id")
	if err != nil {
		return ErrResponse(c, http.StatusBadRequest, "invalid score id")
	}

	score, err := h.s.GetScore(c.Request().Context(), id)
	if err != nil {
		switch {
		case errors.Is(err, store.ErrNotFound):
			return ErrResponse(c, http.StatusNotFound, store.ErrNotFound.Error())
		default:
			c.Logger().Error("failed to get score", "error", err)
			return ErrResponse(c, http.StatusInternalServerError, store.ErrInternalServerError.Error())
		}
	}

	return c.JSON(http.StatusOK, toScoreDetail(*score))
}

func (h *Handler) GetAllScores(c *echo.Context) error {
	page, limit := parsePagination(c)
	offset := (page - 1) * limit

	var matchID *int64
	if raw := c.QueryParam("match_id"); raw != "" {
		id, err := strconv.ParseInt(raw, 10, 64)
		if err != nil {
			return ErrResponse(c, http.StatusBadRequest, "invalid match_id query param")
		}
		matchID = &id
	}

	scores, total, err := h.s.GetAllScores(c.Request().Context(), matchID, limit, offset)
	if err != nil {
		c.Logger().Error("failed to get scores", "error", err)
		return ErrResponse(c, http.StatusInternalServerError, store.ErrInternalServerError.Error())
	}

	dto := make([]ScoreDetailResponse, 0, len(scores))
	for _, sc := range scores {
		dto = append(dto, toScoreDetail(sc))
	}

	return c.JSON(http.StatusOK, PageResponse[ScoreDetailResponse]{
		Data:       dto,
		Page:       page,
		Limit:      limit,
		TotalRows:  total,
		TotalPages: totalPages(total, limit),
	})
}

func (h *Handler) UpdateScore(c *echo.Context) error {
	id, err := echo.PathParam[int64](c, "id")
	if err != nil {
		return ErrResponse(c, http.StatusBadRequest, "invalid score id")
	}

	var req UpdateScoreRequest
	if err := c.Bind(&req); err != nil {
		return ErrResponse(c, http.StatusBadRequest, ErrInvalidFormat.Error())
	}

	score, err := h.s.UpdateScore(c.Request().Context(), service.UpdateScoreParams{
		ID:        id,
		PlayerID:  req.PlayerID,
		SquareID:  req.SquareID,
		Timestamp: req.Timestamp,
	})
	if err != nil {
		switch {
		case errors.Is(err, store.ErrNotFound):
			return ErrResponse(c, http.StatusNotFound, store.ErrNotFound.Error())
		default:
			c.Logger().Error("failed to update score", "error", err)
			return ErrResponse(c, http.StatusBadRequest, err.Error())
		}
	}

	return c.JSON(http.StatusOK, toScoreDetail(*score))
}

func (h *Handler) DeleteScore(c *echo.Context) error {
	id, err := echo.PathParam[int64](c, "id")
	if err != nil {
		return ErrResponse(c, http.StatusBadRequest, "invalid score id")
	}

	if err := h.s.DeleteScore(c.Request().Context(), id); err != nil {
		switch {
		case errors.Is(err, store.ErrNotFound):
			return ErrResponse(c, http.StatusNotFound, store.ErrNotFound.Error())
		default:
			c.Logger().Error("failed to delete score", "error", err)
			return ErrResponse(c, http.StatusInternalServerError, store.ErrInternalServerError.Error())
		}
	}

	return c.NoContent(http.StatusNoContent)
}
