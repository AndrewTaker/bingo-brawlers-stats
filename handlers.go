package main

import (
	"math"
	"net/http"
	"strconv"
	"strings"

	"github.com/labstack/echo/v5"
)

type Handler struct {
	s *Store
}

func NewHandler(store *Store) *Handler {
	return &Handler{s: store}
}

func (h *Handler) GetAllPlayers(c *echo.Context) error {
	players, err := h.s.GetAllPlayers(c.Request().Context())
	if err != nil {
		return c.JSON(http.StatusBadRequest, err)
	}

	return c.JSON(http.StatusOK, players)
}

func (h *Handler) GetAllSquares(c *echo.Context) error {
	type PaginatedResponse struct {
		Data       []DBSquare `json:"data"`
		Page       int        `json:"page"`
		Limit      int        `json:"limit"`
		TotalRows  int        `json:"total_rows"`
		TotalPages int        `json:"total_pages"`
	}

	page, _ := strconv.Atoi(c.QueryParam("page"))
	if page < 1 {
		page = 1
	}

	limit, _ := strconv.Atoi(c.QueryParam("limit"))
	if limit < 1 || limit > 100 {
		limit = 10
	}

	totalRows, err := h.s.CountSquares(c.Request().Context())
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Error counting square rows"})
	}

	offset := (page - 1) * limit

	squares, err := h.s.GetAllSquares(c.Request().Context(), limit, offset)
	if err != nil {
		return c.JSON(http.StatusBadRequest, err)
	}

	totalPages := int(math.Ceil(float64(totalRows) / float64(limit)))

	return c.JSON(http.StatusOK, PaginatedResponse{
		Data:       squares,
		Page:       page,
		Limit:      limit,
		TotalRows:  totalRows,
		TotalPages: totalPages,
	})
}

func (h *Handler) CreateMatchWebGet(c *echo.Context) error {
	type PageVars struct {
		Seasons []DBSeason
		Players []DBPlayer
		Matches []DBMatch
		Error   string
	}

	seasons, err := h.s.GetAllSeasons(c.Request().Context())
	if err != nil {
		return c.Render(http.StatusBadRequest, "create_match.html", PageVars{nil, nil, nil, err.Error()})
	}

	players, err := h.s.GetAllPlayers(c.Request().Context())
	if err != nil {
		return c.Render(http.StatusBadRequest, "create_match.html", PageVars{nil, nil, nil, err.Error()})
	}

	matches, err := h.s.GetAllMatches(c.Request().Context(), -1, -1)
	if err != nil {
		return c.Render(http.StatusBadRequest, "create_match.html", PageVars{nil, nil, nil, err.Error()})
	}

	return c.Render(http.StatusOK, "create_match.html", PageVars{Seasons: seasons, Players: players, Matches: matches})
}

func (h *Handler) CreateMatchWebPost(c *echo.Context) error {
	type PageVars struct {
		Matches []DBMatch
		Seasons []DBSeason
		Players []DBPlayer
		Error   string
	}
	var errors []string
	var vars PageVars

	seasonID, err := echo.FormValue[int](c, "season_id")
	if err != nil {
		return c.JSON(http.StatusBadRequest, err)
	}
	playerOne, err := echo.FormValue[int](c, "player_one_id")
	if err != nil {
		return c.JSON(http.StatusBadRequest, err)
	}
	playerTwo, err := echo.FormValue[int](c, "player_two_id")
	if err != nil {
		return c.JSON(http.StatusBadRequest, err)
	}
	winner, err := echo.FormValue[int](c, "winner_id")
	if err != nil {
		return c.JSON(http.StatusBadRequest, err)
	}

	if playerOne == playerTwo {
		errors = append(errors, "Player can not compete against themselves.")
	}
	if winner != playerOne || winner != playerTwo {
		errors = append(errors, "Selected winner must be either player one or player two")
	}

	if len(errors) != 0 {
		seasons, err := h.s.GetAllSeasons(c.Request().Context())
		if err != nil {
			return c.Render(http.StatusBadRequest, "create_match.html", PageVars{nil, nil, nil, err.Error()})
		}

		players, err := h.s.GetAllPlayers(c.Request().Context())
		if err != nil {
			return c.Render(http.StatusBadRequest, "create_match.html", PageVars{nil, nil, nil, err.Error()})
		}

		matches, err := h.s.GetAllMatches(c.Request().Context(), -1, -1)
		if err != nil {
			return c.Render(http.StatusBadRequest, "create_match.html", PageVars{nil, nil, nil, err.Error()})
		}

		vars.Players = players
		vars.Seasons = seasons
		vars.Matches = matches
		vars.Error = strings.Join(errors, "\n")

		return c.Render(http.StatusBadRequest, "create_match.html", vars)
	}

	if err = h.s.CreateMatch(c.Request().Context(), seasonID, playerOne, playerTwo, winner); err != nil {
		return c.Render(http.StatusBadRequest, "create_match.html", PageVars{nil, nil, nil, err.Error()})
	}

	return c.Redirect(http.StatusSeeOther, "/match/create")
}
