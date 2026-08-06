package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
)

type Player struct {
	ID        int64
	Name      string
	TwitchUrl *string
	Country   *string
}

type UpdatePlayerParams struct {
	ID        int64
	Name      *string
	TwitchUrl *string
	Country   *string
}

func (s *Store) GetAllPlayers(ctx context.Context, limit, offset int) ([]Player, error) {
	players := make([]Player, 0)

	query := "SELECT id, name, twitch_url, country FROM player ORDER BY id LIMIT ? OFFSET ?"

	rows, err := s.db.QueryContext(ctx, query, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var player Player
		if err := rows.Scan(&player.ID, &player.Name, &player.TwitchUrl, &player.Country); err != nil {
			return nil, err
		}
		players = append(players, player)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return players, nil
}

func (s *Store) CountPlayers(ctx context.Context) (int, error) {
	var count int

	if err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM player").Scan(&count); err != nil {
		return 0, err
	}

	return count, nil
}

func (s *Store) CreatePlayer(ctx context.Context, p Player) (int64, error) {
	query := "INSERT INTO player (name, twitch_url, country) VALUES (?, ?, ?) RETURNING id"

	var id int64
	if err := s.db.QueryRowContext(ctx, query, p.Name, p.TwitchUrl, p.Country).Scan(&id); err != nil {
		return 0, fmt.Errorf("store.CreatePlayer err: %w", err)
	}

	return id, nil
}

func (s *Store) GetPlayer(ctx context.Context, id int64) (*Player, error) {
	var p Player

	query := "SELECT id, name, twitch_url, country FROM player WHERE id = ?"

	err := s.db.QueryRowContext(ctx, query, id).Scan(&p.ID, &p.Name, &p.TwitchUrl, &p.Country)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("store.GetPlayer err: %w", err)
	}

	return &p, nil
}

func (s *Store) UpdatePlayer(ctx context.Context, p UpdatePlayerParams) error {
	var setClauses []string
	var args []any

	if p.Name != nil {
		setClauses = append(setClauses, "name = ?")
		args = append(args, *p.Name)
	}
	if p.TwitchUrl != nil {
		setClauses = append(setClauses, "twitch_url = ?")
		args = append(args, *p.TwitchUrl)
	}
	if p.Country != nil {
		setClauses = append(setClauses, "country = ?")
		args = append(args, *p.Country)
	}

	if len(setClauses) == 0 {
		return nil
	}

	query := fmt.Sprintf(
		"UPDATE player SET %s WHERE id = ?",
		strings.Join(setClauses, ", "),
	)
	args = append(args, p.ID)

	res, err := s.db.ExecContext(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("store.UpdatePlayer err: %w", err)
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("store.UpdatePlayer rows check err: %w", err)
	}
	if rowsAffected == 0 {
		return ErrNotFound
	}

	return nil
}

func (s *Store) DeletePlayer(ctx context.Context, id int64) error {
	query := "DELETE FROM player WHERE id = ?"

	res, err := s.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("store.DeletePlayer err: %w", err)
	}

	rows, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("store.DeletePlayer rows check: %w", err)
	}
	if rows == 0 {
		return ErrNotFound
	}

	return nil
}
