package store

import (
	"context"
	"fmt"
)

type Player struct {
	ID        int
	Name      string
	TwitchUrl *string
	Country   *string
}

func (s *Store) GetAllPlayers(ctx context.Context) ([]Player, error) {
	var players []Player

	query := "SELECT id, name, twitch_url, country FROM player"

	rows, err := s.db.QueryContext(ctx, query)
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

func (s *Store) CreatePlayer(ctx context.Context, p Player) (int64, error) {
	query := "INSERT INTO player (name, twitch_url, country) VALUES (?, ?, ?) RETURNING id"

	var id int64
	if err := s.db.QueryRowContext(ctx, query, p.Name, p.TwitchUrl, p.Country).Scan(&id); err != nil {
		return 0, fmt.Errorf("store.CreatePlayer err: %w", err)
	}

	return id, nil
}
