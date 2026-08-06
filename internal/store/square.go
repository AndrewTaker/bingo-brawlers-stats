package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
)

type Square struct {
	ID       int64
	Name     string
	GameType string
}

type UpdateSquareParams struct {
	ID       int64
	Name     *string
	GameType *string
}

func (s *Store) GetAllSquares(ctx context.Context, limit, offset int) ([]Square, error) {
	var squares []Square

	query := "SELECT id, name, game_type FROM square ORDER BY id LIMIT ? OFFSET ?"

	rows, err := s.db.QueryContext(ctx, query, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var square Square
		if err := rows.Scan(&square.ID, &square.Name, &square.GameType); err != nil {
			return nil, err
		}
		squares = append(squares, square)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return squares, nil
}

func (s *Store) CountSquares(ctx context.Context) (int, error) {
	var count int

	if err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM square").Scan(&count); err != nil {
		return 0, err
	}

	return count, nil
}

func (s *Store) CreateSquare(ctx context.Context, sq Square) (int64, error) {
	query := "INSERT INTO square (name, game_type) VALUES (?, ?) RETURNING id"

	var id int64
	if err := s.db.QueryRowContext(ctx, query, sq.Name, sq.GameType).Scan(&id); err != nil {
		return 0, fmt.Errorf("store.CreateSquare err: %w", err)
	}

	return id, nil
}

func (s *Store) GetSquare(ctx context.Context, id int64) (*Square, error) {
	var sq Square

	query := "SELECT id, name, game_type FROM square WHERE id = ?"

	err := s.db.QueryRowContext(ctx, query, id).Scan(&sq.ID, &sq.Name, &sq.GameType)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("store.GetSquare err: %w", err)
	}

	return &sq, nil
}

func (s *Store) UpdateSquare(ctx context.Context, p UpdateSquareParams) error {
	var setClauses []string
	var args []any

	if p.Name != nil {
		setClauses = append(setClauses, "name = ?")
		args = append(args, *p.Name)
	}
	if p.GameType != nil {
		setClauses = append(setClauses, "game_type = ?")
		args = append(args, *p.GameType)
	}

	if len(setClauses) == 0 {
		return nil
	}

	query := fmt.Sprintf(
		"UPDATE square SET %s WHERE id = ?",
		strings.Join(setClauses, ", "),
	)
	args = append(args, p.ID)

	res, err := s.db.ExecContext(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("store.UpdateSquare err: %w", err)
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("store.UpdateSquare rows check err: %w", err)
	}
	if rowsAffected == 0 {
		return ErrNotFound
	}

	return nil
}

func (s *Store) DeleteSquare(ctx context.Context, id int64) error {
	query := "DELETE FROM square WHERE id = ?"

	res, err := s.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("store.DeleteSquare err: %w", err)
	}

	rows, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("store.DeleteSquare rows check: %w", err)
	}
	if rows == 0 {
		return ErrNotFound
	}

	return nil
}
