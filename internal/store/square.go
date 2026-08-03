package store

import "context"

type Square struct {
	ID       int
	Name     string
	GameType string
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
