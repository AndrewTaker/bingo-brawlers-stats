package main

import (
	"net/http"
	"strings"

	"github.com/labstack/echo/v5"
)

func (h *Handler) CreateMatchWebGet(c *echo.Context) error {
	type PageVars struct {
		Seasons []DBSeason
		Players []DBPlayer
		Matches []DBMatchJoin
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

	matches, err := h.s.GetMatchesJoined(c.Request().Context(), -1, -1)
	if err != nil {
		return c.Render(http.StatusBadRequest, "create_match.html", PageVars{nil, nil, nil, err.Error()})
	}

	return c.Render(http.StatusOK, "create_match.html", PageVars{Seasons: seasons, Players: players, Matches: matches})
}

func (h *Handler) CreateMatchWebPost(c *echo.Context) error {
	type PageVars struct {
		Matches []DBMatchJoin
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
	if winner != playerOne && winner != playerTwo {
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

		matches, err := h.s.GetMatchesJoined(c.Request().Context(), -1, -1)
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
