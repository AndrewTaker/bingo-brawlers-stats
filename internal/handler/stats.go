package handler

import (
	"bb/internal/store"
	"errors"
	"net/http"
	"strconv"

	"github.com/labstack/echo/v5"
)

type PlayerRefResponse struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	TwitchUrl string `json:"twitch_url"`
	Country   string `json:"country"`
}

type SeasonRefResponse struct {
	ID     int64 `json:"id"`
	Number int64 `json:"number"`
}

type SquareRefResponse struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	GameType string `json:"game_type"`
}

type OverviewResponse struct {
	TotalPlayers       int            `json:"total_players"`
	TotalSeasons       int            `json:"total_seasons"`
	TotalMatches       int            `json:"total_matches"`
	TotalScores        int            `json:"total_scores"`
	TotalDurationSec   int64          `json:"total_duration_sec"`
	AvgDurationSec     float64        `json:"avg_duration_sec"`
	MatchesByCondition map[string]int `json:"matches_by_condition"`
	MatchesByGameType  map[string]int `json:"matches_by_game_type"`
}

type LeaderboardEntryResponse struct {
	Player            PlayerRefResponse `json:"player"`
	MatchesPlayed     int               `json:"matches_played"`
	Wins              int               `json:"wins"`
	Losses            int               `json:"losses"`
	Draws             int               `json:"draws"`
	WinRate           float64           `json:"win_rate"`
	TotalPoints       int               `json:"total_points"`
	AvgPointsPerMatch float64           `json:"avg_points_per_match"`
	CurrentWinStreak  int               `json:"current_win_streak"`
	BestWinStreak     int               `json:"best_win_streak"`
}

type LeaderboardResponse struct {
	SeasonID *int64                     `json:"season_id"`
	Sort     string                     `json:"sort"`
	Data     []LeaderboardEntryResponse `json:"data"`
}

type PlayerOverallResponse struct {
	MatchesPlayed     int     `json:"matches_played"`
	Wins              int     `json:"wins"`
	Losses            int     `json:"losses"`
	Draws             int     `json:"draws"`
	WinRate           float64 `json:"win_rate"`
	TotalPoints       int     `json:"total_points"`
	AvgPointsPerMatch float64 `json:"avg_points_per_match"`
	CurrentWinStreak  int     `json:"current_win_streak"`
	BestWinStreak     int     `json:"best_win_streak"`
}

type SeasonBreakdownResponse struct {
	Season        SeasonRefResponse `json:"season"`
	MatchesPlayed int               `json:"matches_played"`
	Wins          int               `json:"wins"`
	Losses        int               `json:"losses"`
	Draws         int               `json:"draws"`
	WinRate       float64           `json:"win_rate"`
	Points        int               `json:"points"`
}

type ConditionBreakdownResponse struct {
	Condition     string `json:"condition"`
	MatchesPlayed int    `json:"matches_played"`
	Wins          int    `json:"wins"`
	Losses        int    `json:"losses"`
}

type GameTypeBreakdownResponse struct {
	GameType      string `json:"game_type"`
	MatchesPlayed int    `json:"matches_played"`
	Wins          int    `json:"wins"`
	Losses        int    `json:"losses"`
}

type OpponentBreakdownResponse struct {
	Opponent      PlayerRefResponse `json:"opponent"`
	Meetings      int               `json:"meetings"`
	Wins          int               `json:"wins"`
	Losses        int               `json:"losses"`
	Draws         int               `json:"draws"`
	PointsFor     int               `json:"points_for"`
	PointsAgainst int               `json:"points_against"`
}

type SquareCountResponse struct {
	Square SquareRefResponse `json:"square"`
	Count  int               `json:"count"`
}

type RecentMatchResponse struct {
	MatchID       int64             `json:"match_id"`
	Opponent      PlayerRefResponse `json:"opponent"`
	Result        string            `json:"result"`
	PointsFor     int               `json:"points_for"`
	PointsAgainst int               `json:"points_against"`
	SeasonNumber  int64             `json:"season_number"`
	PlayedAt      string            `json:"played_at"`
	WinCondition  string            `json:"win_condition"`
}

type PlayerStatsResponse struct {
	Player         PlayerRefResponse            `json:"player"`
	Overall        PlayerOverallResponse        `json:"overall"`
	BySeason       []SeasonBreakdownResponse    `json:"by_season"`
	ByCondition    []ConditionBreakdownResponse `json:"by_condition"`
	ByGameType     []GameTypeBreakdownResponse  `json:"by_game_type"`
	VsOpponents    []OpponentBreakdownResponse  `json:"vs_opponents"`
	TopSquares     []SquareCountResponse        `json:"top_squares"`
	FavoriteSquare *SquareCountResponse         `json:"favorite_square"`
	Recent         []RecentMatchResponse        `json:"recent"`
}

type FavoriteSquareResponse struct {
	Player *PlayerRefResponse `json:"player"`
	Season *SeasonRefResponse `json:"season"`
	Square SquareRefResponse  `json:"square"`
	Count  int                `json:"count"`
}

type H2HTotalResponse struct {
	Meetings        int     `json:"meetings"`
	PlayerOneWins   int     `json:"player_one_wins"`
	PlayerTwoWins   int     `json:"player_two_wins"`
	Draws           int     `json:"draws"`
	PlayerOnePoints int     `json:"player_one_points"`
	PlayerTwoPoints int     `json:"player_two_points"`
	AvgDurationSec  float64 `json:"avg_duration_sec"`
}

type H2HSeasonResponse struct {
	Season          SeasonRefResponse `json:"season"`
	Meetings        int               `json:"meetings"`
	PlayerOneWins   int               `json:"player_one_wins"`
	PlayerTwoWins   int               `json:"player_two_wins"`
	Draws           int               `json:"draws"`
	PlayerOnePoints int               `json:"player_one_points"`
	PlayerTwoPoints int               `json:"player_two_points"`
}

type HeadToHeadResponse struct {
	PlayerOne PlayerRefResponse   `json:"player_one"`
	PlayerTwo PlayerRefResponse   `json:"player_two"`
	Overall   H2HTotalResponse    `json:"overall"`
	BySeason  []H2HSeasonResponse `json:"by_season"`
}

type ChampionRefResponse struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	Wins int    `json:"wins"`
}

type SeasonPlayerEntryResponse struct {
	Player        PlayerRefResponse `json:"player"`
	MatchesPlayed int               `json:"matches_played"`
	Wins          int               `json:"wins"`
	Losses        int               `json:"losses"`
	Draws         int               `json:"draws"`
	WinRate       float64           `json:"win_rate"`
	Points        int               `json:"points"`
}

type SeasonStatsResponse struct {
	Season       SeasonRefResponse           `json:"season"`
	TotalMatches int                         `json:"total_matches"`
	TotalScores  int                         `json:"total_scores"`
	PlayersCount int                         `json:"players_count"`
	Champion     *ChampionRefResponse        `json:"champion"`
	RunnerUp     *ChampionRefResponse        `json:"runner_up"`
	TopPlayers   []SeasonPlayerEntryResponse `json:"top_players"`
}

type SquareEarliestResponse struct {
	Square          SquareRefResponse `json:"square"`
	Count           int               `json:"count"`
	AvgTimestampSec float64           `json:"avg_timestamp_sec"`
	FirstCount      int               `json:"first_count"`
}

type SquareStatsResponse struct {
	TotalSquares     int                      `json:"total_squares"`
	TotalCompletions int                      `json:"total_completions"`
	MostCompleted    []SquareCountResponse    `json:"most_completed"`
	Earliest         []SquareEarliestResponse `json:"earliest"`
	LeastCompleted   []SquareCountResponse    `json:"least_completed"`
}

func toPlayerRef(p store.Player) PlayerRefResponse {
	return PlayerRefResponse{
		ID:        p.ID,
		Name:      p.Name,
		TwitchUrl: Deref(p.TwitchUrl),
		Country:   Deref(p.Country),
	}
}

func toSeasonRef(s store.Season) SeasonRefResponse {
	return SeasonRefResponse{ID: s.ID, Number: s.Number}
}

func toSquareRef(s store.Square) SquareRefResponse {
	return SquareRefResponse{ID: s.ID, Name: s.Name, GameType: s.GameType}
}

func (h *Handler) GetOverviewStats(c *echo.Context) error {
	overview, err := h.s.GetOverview(c.Request().Context())
	if err != nil {
		c.Logger().Error("failed to get overview stats", "error", err)
		return ErrResponse(c, http.StatusInternalServerError, store.ErrInternalServerError.Error())
	}

	return c.JSON(http.StatusOK, OverviewResponse{
		TotalPlayers:       overview.TotalPlayers,
		TotalSeasons:       overview.TotalSeasons,
		TotalMatches:       overview.TotalMatches,
		TotalScores:        overview.TotalScores,
		TotalDurationSec:   overview.TotalDurationSec,
		AvgDurationSec:     overview.AvgDurationSec,
		MatchesByCondition: overview.MatchesByCondition,
		MatchesByGameType:  overview.MatchesByGameType,
	})
}

func (h *Handler) GetLeaderboardStats(c *echo.Context) error {
	var seasonID *int64
	if raw := c.QueryParam("season_id"); raw != "" {
		id, err := strconv.ParseInt(raw, 10, 64)
		if err != nil {
			return ErrResponse(c, http.StatusBadRequest, "invalid season_id")
		}
		seasonID = &id
	}

	sortBy := c.QueryParam("sort")
	if sortBy == "" {
		sortBy = "wins"
	}
	switch sortBy {
	case "wins", "win_rate", "points", "matches":
	default:
		sortBy = "wins"
	}

	entries, err := h.s.GetLeaderboard(c.Request().Context(), seasonID, sortBy)
	if err != nil {
		switch {
		case errors.Is(err, store.ErrNotFound):
			return ErrResponse(c, http.StatusNotFound, store.ErrNotFound.Error())
		default:
			c.Logger().Error("failed to get leaderboard", "error", err)
			return ErrResponse(c, http.StatusInternalServerError, store.ErrInternalServerError.Error())
		}
	}

	dto := make([]LeaderboardEntryResponse, 0, len(entries))
	for _, e := range entries {
		dto = append(dto, LeaderboardEntryResponse{
			Player:            toPlayerRef(e.Player),
			MatchesPlayed:     e.MatchesPlayed,
			Wins:              e.Wins,
			Losses:            e.Losses,
			Draws:             e.Draws,
			WinRate:           e.WinRate,
			TotalPoints:       e.TotalPoints,
			AvgPointsPerMatch: e.AvgPointsPerMatch,
			CurrentWinStreak:  e.CurrentWinStreak,
			BestWinStreak:     e.BestWinStreak,
		})
	}

	return c.JSON(http.StatusOK, LeaderboardResponse{
		SeasonID: seasonID,
		Sort:     sortBy,
		Data:     dto,
	})
}

func (h *Handler) GetPlayerStats(c *echo.Context) error {
	id, err := echo.PathParam[int64](c, "id")
	if err != nil {
		return ErrResponse(c, http.StatusBadRequest, "invalid player id")
	}

	var seasonID *int64
	if raw := c.QueryParam("season_id"); raw != "" {
		id, err := strconv.ParseInt(raw, 10, 64)
		if err != nil {
			return ErrResponse(c, http.StatusBadRequest, "invalid season_id")
		}
		seasonID = &id
	}

	stats, err := h.s.GetPlayerStats(c.Request().Context(), id, seasonID)
	if err != nil {
		switch {
		case errors.Is(err, store.ErrNotFound):
			return ErrResponse(c, http.StatusNotFound, store.ErrNotFound.Error())
		default:
			c.Logger().Error("failed to get player stats", "error", err)
			return ErrResponse(c, http.StatusInternalServerError, store.ErrInternalServerError.Error())
		}
	}

	resp := PlayerStatsResponse{
		Player: toPlayerRef(stats.Player),
		Overall: PlayerOverallResponse{
			MatchesPlayed:     stats.Overall.MatchesPlayed,
			Wins:              stats.Overall.Wins,
			Losses:            stats.Overall.Losses,
			Draws:             stats.Overall.Draws,
			WinRate:           stats.Overall.WinRate,
			TotalPoints:       stats.Overall.TotalPoints,
			AvgPointsPerMatch: stats.Overall.AvgPointsPerMatch,
			CurrentWinStreak:  stats.Overall.CurrentWinStreak,
			BestWinStreak:     stats.Overall.BestWinStreak,
		},
		BySeason:    make([]SeasonBreakdownResponse, 0, len(stats.BySeason)),
		ByCondition: make([]ConditionBreakdownResponse, 0, len(stats.ByCondition)),
		ByGameType:  make([]GameTypeBreakdownResponse, 0, len(stats.ByGameType)),
		VsOpponents: make([]OpponentBreakdownResponse, 0, len(stats.VsOpponents)),
		TopSquares:  make([]SquareCountResponse, 0, len(stats.TopSquares)),
		Recent:      make([]RecentMatchResponse, 0, len(stats.Recent)),
	}

	for _, sb := range stats.BySeason {
		resp.BySeason = append(resp.BySeason, SeasonBreakdownResponse{
			Season:        toSeasonRef(sb.Season),
			MatchesPlayed: sb.MatchesPlayed,
			Wins:          sb.Wins,
			Losses:        sb.Losses,
			Draws:         sb.Draws,
			WinRate:       sb.WinRate,
			Points:        sb.Points,
		})
	}
	for _, cb := range stats.ByCondition {
		resp.ByCondition = append(resp.ByCondition, ConditionBreakdownResponse{
			Condition:     cb.Condition,
			MatchesPlayed: cb.MatchesPlayed,
			Wins:          cb.Wins,
			Losses:        cb.Losses,
		})
	}
	for _, gb := range stats.ByGameType {
		resp.ByGameType = append(resp.ByGameType, GameTypeBreakdownResponse{
			GameType:      gb.GameType,
			MatchesPlayed: gb.MatchesPlayed,
			Wins:          gb.Wins,
			Losses:        gb.Losses,
		})
	}
	for _, ob := range stats.VsOpponents {
		resp.VsOpponents = append(resp.VsOpponents, OpponentBreakdownResponse{
			Opponent:      toPlayerRef(ob.Opponent),
			Meetings:      ob.Meetings,
			Wins:          ob.Wins,
			Losses:        ob.Losses,
			Draws:         ob.Draws,
			PointsFor:     ob.PointsFor,
			PointsAgainst: ob.PointsAgainst,
		})
	}
	for _, sq := range stats.TopSquares {
		resp.TopSquares = append(resp.TopSquares, SquareCountResponse{
			Square: toSquareRef(sq.Square),
			Count:  sq.Count,
		})
	}
	if stats.FavoriteSquare != nil {
		resp.FavoriteSquare = &SquareCountResponse{
			Square: toSquareRef(stats.FavoriteSquare.Square),
			Count:  stats.FavoriteSquare.Count,
		}
	}
	for _, r := range stats.Recent {
		resp.Recent = append(resp.Recent, RecentMatchResponse{
			MatchID:       r.MatchID,
			Opponent:      toPlayerRef(r.Opponent),
			Result:        r.Result,
			PointsFor:     r.PointsFor,
			PointsAgainst: r.PointsAgainst,
			SeasonNumber:  r.SeasonNumber,
			PlayedAt:      r.PlayedAt.Format("2006-01-02 15:04:05"),
			WinCondition:  r.WinCondition,
		})
	}

	return c.JSON(http.StatusOK, resp)
}

func (h *Handler) GetHeadToHeadStats(c *echo.Context) error {
	p1, err := strconv.ParseInt(c.QueryParam("player_one_id"), 10, 64)
	if err != nil || p1 <= 0 {
		return ErrResponse(c, http.StatusBadRequest, "invalid player_one_id")
	}
	p2, err := strconv.ParseInt(c.QueryParam("player_two_id"), 10, 64)
	if err != nil || p2 <= 0 {
		return ErrResponse(c, http.StatusBadRequest, "invalid player_two_id")
	}

	h2h, err := h.s.GetHeadToHead(c.Request().Context(), p1, p2)
	if err != nil {
		switch {
		case errors.Is(err, store.ErrNotFound):
			return ErrResponse(c, http.StatusNotFound, store.ErrNotFound.Error())
		default:
			c.Logger().Error("failed to get head to head stats", "error", err)
			return ErrResponse(c, http.StatusBadRequest, err.Error())
		}
	}

	resp := HeadToHeadResponse{
		PlayerOne: toPlayerRef(h2h.PlayerOne),
		PlayerTwo: toPlayerRef(h2h.PlayerTwo),
		Overall: H2HTotalResponse{
			Meetings:        h2h.Overall.Meetings,
			PlayerOneWins:   h2h.Overall.PlayerOneWins,
			PlayerTwoWins:   h2h.Overall.PlayerTwoWins,
			Draws:           h2h.Overall.Draws,
			PlayerOnePoints: h2h.Overall.PlayerOnePoints,
			PlayerTwoPoints: h2h.Overall.PlayerTwoPoints,
			AvgDurationSec:  h2h.Overall.AvgDurationSec,
		},
		BySeason: make([]H2HSeasonResponse, 0, len(h2h.BySeason)),
	}
	for _, hb := range h2h.BySeason {
		resp.BySeason = append(resp.BySeason, H2HSeasonResponse{
			Season:          toSeasonRef(hb.Season),
			Meetings:        hb.Meetings,
			PlayerOneWins:   hb.PlayerOneWins,
			PlayerTwoWins:   hb.PlayerTwoWins,
			Draws:           hb.Draws,
			PlayerOnePoints: hb.PlayerOnePoints,
			PlayerTwoPoints: hb.PlayerTwoPoints,
		})
	}

	return c.JSON(http.StatusOK, resp)
}

func (h *Handler) GetFavoriteSquareStats(c *echo.Context) error {
	var playerID *int64
	if raw := c.QueryParam("player_id"); raw != "" {
		id, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || id <= 0 {
			return ErrResponse(c, http.StatusBadRequest, "invalid player_id")
		}
		playerID = &id
	}

	var seasonID *int64
	if raw := c.QueryParam("season_id"); raw != "" {
		id, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || id <= 0 {
			return ErrResponse(c, http.StatusBadRequest, "invalid season_id")
		}
		seasonID = &id
	}

	fav, err := h.s.GetFavoriteSquare(c.Request().Context(), playerID, seasonID)
	if err != nil {
		switch {
		case errors.Is(err, store.ErrNotFound):
			return ErrResponse(c, http.StatusNotFound, store.ErrNotFound.Error())
		default:
			c.Logger().Error("failed to get favorite square", "error", err)
			return ErrResponse(c, http.StatusInternalServerError, store.ErrInternalServerError.Error())
		}
	}

	resp := FavoriteSquareResponse{
		Square: toSquareRef(fav.Square.Square),
		Count:  fav.Square.Count,
	}
	if fav.Player != nil {
		p := toPlayerRef(*fav.Player)
		resp.Player = &p
	}
	if fav.Season != nil {
		s := toSeasonRef(*fav.Season)
		resp.Season = &s
	}

	return c.JSON(http.StatusOK, resp)
}

func (h *Handler) GetSeasonStats(c *echo.Context) error {
	seasons, err := h.s.GetSeasons(c.Request().Context())
	if err != nil {
		c.Logger().Error("failed to get season stats", "error", err)
		return ErrResponse(c, http.StatusInternalServerError, store.ErrInternalServerError.Error())
	}

	dto := make([]SeasonStatsResponse, 0, len(seasons))
	for _, ss := range seasons {
		item := SeasonStatsResponse{
			Season:       toSeasonRef(ss.Season),
			TotalMatches: ss.TotalMatches,
			TotalScores:  ss.TotalScores,
			PlayersCount: ss.PlayersCount,
			TopPlayers:   make([]SeasonPlayerEntryResponse, 0, len(ss.TopPlayers)),
		}

		if ss.Champion != nil {
			item.Champion = &ChampionRefResponse{
				ID:   ss.Champion.ID,
				Name: ss.Champion.Name,
				Wins: ss.Champion.Wins,
			}
		}
		if ss.RunnerUp != nil {
			item.RunnerUp = &ChampionRefResponse{
				ID:   ss.RunnerUp.ID,
				Name: ss.RunnerUp.Name,
				Wins: ss.RunnerUp.Wins,
			}
		}
		for _, tp := range ss.TopPlayers {
			item.TopPlayers = append(item.TopPlayers, SeasonPlayerEntryResponse{
				Player:        toPlayerRef(tp.Player),
				MatchesPlayed: tp.MatchesPlayed,
				Wins:          tp.Wins,
				Losses:        tp.Losses,
				Draws:         tp.Draws,
				WinRate:       tp.WinRate,
				Points:        tp.Points,
			})
		}

		dto = append(dto, item)
	}

	return c.JSON(http.StatusOK, map[string]any{"data": dto})
}

func (h *Handler) GetSquareStats(c *echo.Context) error {
	stats, err := h.s.GetSquareStats(c.Request().Context())
	if err != nil {
		c.Logger().Error("failed to get square stats", "error", err)
		return ErrResponse(c, http.StatusInternalServerError, store.ErrInternalServerError.Error())
	}

	most := make([]SquareCountResponse, 0, len(stats.MostCompleted))
	for _, sc := range stats.MostCompleted {
		most = append(most, SquareCountResponse{Square: toSquareRef(sc.Square), Count: sc.Count})
	}

	earliest := make([]SquareEarliestResponse, 0, len(stats.Earliest))
	for _, se := range stats.Earliest {
		earliest = append(earliest, SquareEarliestResponse{
			Square:          toSquareRef(se.Square),
			Count:           se.Count,
			AvgTimestampSec: se.AvgTimestampSec,
			FirstCount:      se.FirstCount,
		})
	}

	least := make([]SquareCountResponse, 0, len(stats.LeastCompleted))
	for _, sc := range stats.LeastCompleted {
		least = append(least, SquareCountResponse{Square: toSquareRef(sc.Square), Count: sc.Count})
	}

	return c.JSON(http.StatusOK, SquareStatsResponse{
		TotalSquares:     stats.TotalSquares,
		TotalCompletions: stats.TotalCompletions,
		MostCompleted:    most,
		Earliest:         earliest,
		LeastCompleted:   least,
	})
}
