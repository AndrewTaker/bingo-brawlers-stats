package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
)

type Score struct {
	ID        int64
	MatchID   int64
	PlayerID  int64
	SquareID  int64
	Timestamp int
}

type NamedRef struct {
	ID   int64
	Name string
}

type ScoreJoin struct {
	ID        int64
	MatchID   int64
	Player    NamedRef
	Square    NamedRef
	Timestamp int
}

type UpdateScoreParams struct {
	ID        int64
	PlayerID  *int64
	SquareID  *int64
	Timestamp *int
}

const scoreSelect = `
SELECT
	sc.id, sc.match_id,
	pl.id, pl.name,
	sq.id, sq.name,
	sc.timestamp
FROM score sc
JOIN player pl ON sc.player_id = pl.id
JOIN square sq ON sc.square_id = sq.id
`

func scanScoreJoin(row interface{ Scan(...any) error }, sc *ScoreJoin) error {
	return row.Scan(
		&sc.ID, &sc.MatchID,
		&sc.Player.ID, &sc.Player.Name,
		&sc.Square.ID, &sc.Square.Name,
		&sc.Timestamp,
	)
}

func (s *Store) GetAllScores(ctx context.Context, matchID *int64, limit, offset int) ([]ScoreJoin, error) {
	query := scoreSelect
	args := make([]any, 0)

	if matchID != nil {
		query += "WHERE sc.match_id = ? "
		args = append(args, *matchID)
	}
	query += "ORDER BY sc.match_id DESC, sc.timestamp DESC, sc.id DESC LIMIT ? OFFSET ?"
	args = append(args, limit, offset)

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("store.GetAllScores err: %w", err)
	}
	defer rows.Close()

	scores := make([]ScoreJoin, 0)
	for rows.Next() {
		var sc ScoreJoin
		if err := scanScoreJoin(rows, &sc); err != nil {
			return nil, fmt.Errorf("store.GetAllScores scan err: %w", err)
		}
		scores = append(scores, sc)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return scores, nil
}

func (s *Store) CountScores(ctx context.Context, matchID *int64) (int, error) {
	query := "SELECT COUNT(*) FROM score"
	args := make([]any, 0)

	if matchID != nil {
		query += " WHERE match_id = ?"
		args = append(args, *matchID)
	}

	var count int
	if err := s.db.QueryRowContext(ctx, query, args...).Scan(&count); err != nil {
		return 0, err
	}

	return count, nil
}

func (s *Store) GetScore(ctx context.Context, id int64) (*ScoreJoin, error) {
	query := scoreSelect + "WHERE sc.id = ?"

	var sc ScoreJoin
	err := scanScoreJoin(s.db.QueryRowContext(ctx, query, id), &sc)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("store.GetScore err: %w", err)
	}

	return &sc, nil
}

func (s *Store) CreateScore(ctx context.Context, sc Score) (int64, error) {
	query := "INSERT INTO score (match_id, player_id, square_id, timestamp) VALUES (?, ?, ?, ?) RETURNING id"

	var id int64
	if err := s.db.QueryRowContext(ctx, query, sc.MatchID, sc.PlayerID, sc.SquareID, sc.Timestamp).Scan(&id); err != nil {
		return 0, fmt.Errorf("store.CreateScore err: %w", err)
	}

	return id, nil
}

func (s *Store) UpdateScore(ctx context.Context, p UpdateScoreParams) error {
	var setClauses []string
	var args []any

	if p.PlayerID != nil {
		setClauses = append(setClauses, "player_id = ?")
		args = append(args, *p.PlayerID)
	}
	if p.SquareID != nil {
		setClauses = append(setClauses, "square_id = ?")
		args = append(args, *p.SquareID)
	}
	if p.Timestamp != nil {
		setClauses = append(setClauses, "timestamp = ?")
		args = append(args, *p.Timestamp)
	}

	if len(setClauses) == 0 {
		return nil
	}

	query := fmt.Sprintf(
		"UPDATE score SET %s WHERE id = ?",
		strings.Join(setClauses, ", "),
	)
	args = append(args, p.ID)

	res, err := s.db.ExecContext(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("store.UpdateScore err: %w", err)
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("store.UpdateScore rows check err: %w", err)
	}
	if rowsAffected == 0 {
		return ErrNotFound
	}

	return nil
}

func (s *Store) DeleteScore(ctx context.Context, id int64) error {
	query := "DELETE FROM score WHERE id = ?"

	res, err := s.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("store.DeleteScore err: %w", err)
	}

	rows, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("store.DeleteScore rows check: %w", err)
	}
	if rows == 0 {
		return ErrNotFound
	}

	return nil
}
