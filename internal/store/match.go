package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
)

type Match struct {
	ID              int64
	PlayerOneID     int64
	PlayerOnePoints int
	PlayerTwoID     int64
	PlayerTwoPoints int
	WinnerID        *int64
	SeasonID        int64
	PlayedAt        time.Time
	WinCondition    string
	GameType        string
	Duration        int
}

type MatchPlayer struct {
	ID     int64
	Name   string
	Points int
}

type MatchSeason struct {
	ID     int64
	Number int64
}

type MatchJoin struct {
	ID           int64
	PlayerOne    MatchPlayer
	PlayerTwo    MatchPlayer
	WinnerID     *int64
	WinnerName   *string
	Season       MatchSeason
	PlayedAt     time.Time
	WinCondition string
	GameType     string
	Duration     int
}

type CreateMatchParams struct {
	PlayerOneID  int64
	PlayerTwoID  int64
	WinnerID     *int64
	SeasonID     int64
	PlayedAt     *time.Time
	WinCondition string
	GameType     string
	Duration     int
}

type UpdateMatchParams struct {
	ID           int64
	PlayerOneID  *int64
	PlayerTwoID  *int64
	WinnerID     *int64
	WinnerSet    bool
	SeasonID     *int64
	PlayedAt     *time.Time
	WinCondition *string
	GameType     *string
	Duration     *int
}

const matchSelect = `
SELECT
	m.id,
	p1.id, p1.name, m.player_one_points,
	p2.id, p2.name, m.player_two_points,
	m.winner_id, COALESCE(w.name, ''),
	s.id, s.number,
	m.played_at, m.win_condition, m.game_type, m.duration
FROM match m
JOIN player p1 ON m.player_one_id = p1.id
JOIN player p2 ON m.player_two_id = p2.id
LEFT JOIN player w ON m.winner_id = w.id
JOIN season s ON m.season_id = s.id
`

func scanMatchJoin(row interface{ Scan(...any) error }, m *MatchJoin) error {
	var winnerID sql.NullInt64
	var winnerName string
	var playedAt sql.NullTime

	err := row.Scan(
		&m.ID,
		&m.PlayerOne.ID, &m.PlayerOne.Name, &m.PlayerOne.Points,
		&m.PlayerTwo.ID, &m.PlayerTwo.Name, &m.PlayerTwo.Points,
		&winnerID, &winnerName,
		&m.Season.ID, &m.Season.Number,
		&playedAt, &m.WinCondition, &m.GameType, &m.Duration,
	)
	if err != nil {
		return err
	}

	m.PlayedAt = playedAt.Time

	if winnerID.Valid {
		m.WinnerID = &winnerID.Int64
		m.WinnerName = &winnerName
	}

	return nil
}

func (s *Store) GetAllMatches(ctx context.Context, limit, offset int) ([]MatchJoin, error) {
	query := matchSelect + "ORDER BY m.id DESC LIMIT ? OFFSET ?"

	rows, err := s.db.QueryContext(ctx, query, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("store.GetAllMatches err: %w", err)
	}
	defer rows.Close()

	matches := make([]MatchJoin, 0)
	for rows.Next() {
		var m MatchJoin
		if err := scanMatchJoin(rows, &m); err != nil {
			return nil, fmt.Errorf("store.GetAllMatches scan err: %w", err)
		}
		matches = append(matches, m)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return matches, nil
}

func (s *Store) CountMatches(ctx context.Context) (int, error) {
	var count int

	if err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM match").Scan(&count); err != nil {
		return 0, err
	}

	return count, nil
}

func (s *Store) GetMatch(ctx context.Context, id int64) (*MatchJoin, error) {
	query := matchSelect + "WHERE m.id = ?"

	var m MatchJoin
	err := scanMatchJoin(s.db.QueryRowContext(ctx, query, id), &m)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("store.GetMatch err: %w", err)
	}

	return &m, nil
}

func (s *Store) CreateMatch(ctx context.Context, p CreateMatchParams) (int64, error) {
	query := `
	INSERT INTO match (player_one_id, player_two_id, winner_id, season_id, played_at, win_condition, game_type, duration)
	VALUES (?, ?, ?, ?, ?, ?, ?, ?) RETURNING id
	`

	var id int64
	err := s.db.QueryRowContext(ctx, query,
		p.PlayerOneID,
		p.PlayerTwoID,
		p.WinnerID,
		p.SeasonID,
		p.PlayedAt.Format("2006-01-02"),
		p.WinCondition,
		p.GameType,
		p.Duration,
	).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("store.CreateMatch err: %w", err)
	}

	return id, nil
}

func (s *Store) UpdateMatch(ctx context.Context, p UpdateMatchParams) error {
	var setClauses []string
	var args []any

	if p.PlayerOneID != nil {
		setClauses = append(setClauses, "player_one_id = ?")
		args = append(args, *p.PlayerOneID)
	}
	if p.PlayerTwoID != nil {
		setClauses = append(setClauses, "player_two_id = ?")
		args = append(args, *p.PlayerTwoID)
	}
	if p.WinnerSet {
		setClauses = append(setClauses, "winner_id = ?")
		if p.WinnerID != nil {
			args = append(args, *p.WinnerID)
		} else {
			args = append(args, nil)
		}
	}
	if p.SeasonID != nil {
		setClauses = append(setClauses, "season_id = ?")
		args = append(args, *p.SeasonID)
	}
	if p.PlayedAt != nil {
		setClauses = append(setClauses, "played_at = ?")
		args = append(args, p.PlayedAt.Format("2006-01-02"))
	}
	if p.WinCondition != nil {
		setClauses = append(setClauses, "win_condition = ?")
		args = append(args, *p.WinCondition)
	}
	if p.GameType != nil {
		setClauses = append(setClauses, "game_type = ?")
		args = append(args, *p.GameType)
	}
	if p.Duration != nil {
		setClauses = append(setClauses, "duration = ?")
		args = append(args, *p.Duration)
	}

	if len(setClauses) == 0 {
		return nil
	}

	query := fmt.Sprintf(
		"UPDATE match SET %s WHERE id = ?",
		strings.Join(setClauses, ", "),
	)
	args = append(args, p.ID)

	res, err := s.db.ExecContext(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("store.UpdateMatch err: %w", err)
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("store.UpdateMatch rows check err: %w", err)
	}
	if rowsAffected == 0 {
		return ErrNotFound
	}

	return nil
}

func (s *Store) UpdateMatchPoints(ctx context.Context, matchID int64, playerOnePoints, playerTwoPoints int) error {
	query := "UPDATE match SET player_one_points = ?, player_two_points = ? WHERE id = ?"

	res, err := s.db.ExecContext(ctx, query, playerOnePoints, playerTwoPoints, matchID)
	if err != nil {
		return fmt.Errorf("store.UpdateMatchPoints err: %w", err)
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("store.UpdateMatchPoints rows check err: %w", err)
	}
	if rowsAffected == 0 {
		return ErrNotFound
	}

	return nil
}

func (s *Store) DeleteMatch(ctx context.Context, id int64) error {
	query := "DELETE FROM match WHERE id = ?"

	res, err := s.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("store.DeleteMatch err: %w", err)
	}

	rows, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("store.DeleteMatch rows check: %w", err)
	}
	if rows == 0 {
		return ErrNotFound
	}

	return nil
}

func (s *Store) CountScoresByPlayer(ctx context.Context, matchID int64) (map[int64]int, error) {
	query := "SELECT player_id, COUNT(*) FROM score WHERE match_id = ? GROUP BY player_id"

	rows, err := s.db.QueryContext(ctx, query, matchID)
	if err != nil {
		return nil, fmt.Errorf("store.CountScoresByPlayer err: %w", err)
	}
	defer rows.Close()

	points := make(map[int64]int)
	for rows.Next() {
		var playerID int64
		var count int
		if err := rows.Scan(&playerID, &count); err != nil {
			return nil, fmt.Errorf("store.CountScoresByPlayer scan err: %w", err)
		}
		points[playerID] = count
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return points, nil
}
