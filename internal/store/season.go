package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

type Season struct {
	ID     int64
	Number int64
}

func (s *Store) GetAllSeasons(ctx context.Context, limit, offset int) ([]Season, error) {
	seasons := make([]Season, 0)

	query := "SELECT id, number FROM season ORDER BY id LIMIT ? OFFSET ?"

	rows, err := s.db.QueryContext(ctx, query, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var s Season
		if err := rows.Scan(&s.ID, &s.Number); err != nil {
			return nil, err
		}
		seasons = append(seasons, s)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return seasons, nil
}

func (s *Store) CountSeasons(ctx context.Context) (int, error) {
	var count int

	if err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM season").Scan(&count); err != nil {
		return 0, err
	}

	return count, nil
}

func (s *Store) CreateSeason(ctx context.Context, number int64) (int64, error) {
	query := "INSERT INTO season (number) VALUES (?) RETURNING id"

	var id int64
	if err := s.db.QueryRowContext(ctx, query, number).Scan(&id); err != nil {
		return 0, fmt.Errorf("store.CreateSeason err: %w", err)
	}

	return id, nil
}

func (s *Store) GetSeason(ctx context.Context, id int64) (*Season, error) {
	var season Season

	query := "SELECT id, number FROM season WHERE id = ?"

	err := s.db.QueryRowContext(ctx, query, id).Scan(&season.ID, &season.Number)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("store.GetSeason err: %w", err)
	}

	return &season, nil
}

func (s *Store) UpdateSeason(ctx context.Context, id, number int64) error {
	query := "UPDATE season SET number = ? WHERE id = ?"

	res, err := s.db.ExecContext(ctx, query, number, id)
	if err != nil {
		return fmt.Errorf("store.UpdateSeason err: %w", err)
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("store.UpdateSeason rows check err: %w", err)
	}
	if rowsAffected == 0 {
		return ErrNotFound
	}

	return nil
}

func (s *Store) DeleteSeason(ctx context.Context, id int64) error {
	query := "DELETE FROM season WHERE id = ?"

	res, err := s.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("store.DeleteSeason err: %w", err)
	}

	rows, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("store.DeleteSeason rows check: %w", err)
	}
	if rows == 0 {
		return ErrNotFound
	}

	return nil
}
