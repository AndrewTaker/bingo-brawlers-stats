package store

import (
	"context"
	"fmt"
	"time"
)

type MatchStats struct {
	ID              int64
	PlayerOneID     int64
	PlayerOneName   string
	PlayerOnePoints int
	PlayerTwoID     int64
	PlayerTwoName   string
	PlayerTwoPoints int
	WinnerID        *int64
	SeasonID        int64
	SeasonNumber    int64
	PlayedAt        time.Time
	WinCondition    string
	GameType        string
	Duration        int
}

type ScoreStats struct {
	MatchID    int64
	PlayerID   int64
	SquareID   int64
	SquareName string
	GameType   string
	Timestamp  int
}

func (s *Store) AllMatches(ctx context.Context) ([]MatchStats, error) {
	query := `
	SELECT
		m.id,
		m.player_one_id, p1.name, m.player_one_points,
		m.player_two_id, p2.name, m.player_two_points,
		m.winner_id,
		m.season_id, se.number,
		m.played_at, m.win_condition, m.game_type, m.duration
	FROM match m
	JOIN player p1 ON m.player_one_id = p1.id
	JOIN player p2 ON m.player_two_id = p2.id
	JOIN season se ON m.season_id = se.id
	ORDER BY m.played_at, m.id
	`

	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("store.AllMatches err: %w", err)
	}
	defer rows.Close()

	matches := make([]MatchStats, 0)
	for rows.Next() {
		var m MatchStats
		if err := rows.Scan(
			&m.ID,
			&m.PlayerOneID, &m.PlayerOneName, &m.PlayerOnePoints,
			&m.PlayerTwoID, &m.PlayerTwoName, &m.PlayerTwoPoints,
			&m.WinnerID,
			&m.SeasonID, &m.SeasonNumber,
			&m.PlayedAt, &m.WinCondition, &m.GameType, &m.Duration,
		); err != nil {
			return nil, fmt.Errorf("store.AllMatches scan err: %w", err)
		}
		matches = append(matches, m)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return matches, nil
}

func (s *Store) AllScores(ctx context.Context) ([]ScoreStats, error) {
	query := `
	SELECT sc.match_id, sc.player_id, sq.id, sq.name, sq.game_type, sc.timestamp
	FROM score sc
	JOIN square sq ON sc.square_id = sq.id
	ORDER BY sc.match_id, sc.id
	`

	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("store.AllScores err: %w", err)
	}
	defer rows.Close()

	scores := make([]ScoreStats, 0)
	for rows.Next() {
		var sc ScoreStats
		if err := rows.Scan(
			&sc.MatchID, &sc.PlayerID,
			&sc.SquareID, &sc.SquareName, &sc.GameType,
			&sc.Timestamp,
		); err != nil {
			return nil, fmt.Errorf("store.AllScores scan err: %w", err)
		}
		scores = append(scores, sc)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return scores, nil
}

func (s *Store) AllPlayers(ctx context.Context) ([]Player, error) {
	query := "SELECT id, name, twitch_url, country FROM player ORDER BY id"

	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("store.AllPlayers err: %w", err)
	}
	defer rows.Close()

	players := make([]Player, 0)
	for rows.Next() {
		var p Player
		if err := rows.Scan(&p.ID, &p.Name, &p.TwitchUrl, &p.Country); err != nil {
			return nil, fmt.Errorf("store.AllPlayers scan err: %w", err)
		}
		players = append(players, p)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return players, nil
}

func (s *Store) AllSquares(ctx context.Context) ([]Square, error) {
	query := "SELECT id, name, game_type FROM square ORDER BY id"

	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("store.AllSquares err: %w", err)
	}
	defer rows.Close()

	squares := make([]Square, 0)
	for rows.Next() {
		var sq Square
		if err := rows.Scan(&sq.ID, &sq.Name, &sq.GameType); err != nil {
			return nil, fmt.Errorf("store.AllSquares scan err: %w", err)
		}
		squares = append(squares, sq)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return squares, nil
}

func (s *Store) AllSeasons(ctx context.Context) ([]Season, error) {
	query := "SELECT id, number FROM season ORDER BY number"

	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("store.AllSeasons err: %w", err)
	}
	defer rows.Close()

	seasons := make([]Season, 0)
	for rows.Next() {
		var se Season
		if err := rows.Scan(&se.ID, &se.Number); err != nil {
			return nil, fmt.Errorf("store.AllSeasons scan err: %w", err)
		}
		seasons = append(seasons, se)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return seasons, nil
}
