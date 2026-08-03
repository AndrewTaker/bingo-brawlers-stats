package store

import "context"

type dbPlayer struct {
	ID        int
	Name      string
	TwitchUrl string
	Country   string
}

type CreatePlayerRequest struct {
	Name      string  `json:"name"`
	TwitchUrl *string `json:"twitch_url"`
	Country   *string `json:"country"`
}

func (s *Store) GetAllPlayers(ctx context.Context) ([]dbPlayer, error) {
	var players []dbPlayer

	query := "SELECT id, name, twitch_url, country FROM player"

	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var player dbPlayer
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

func (s *Store) CreatePlayer(ctx context.Context) error {
	query := "INSERT INTO player (name, twitch_url, country) VALUES (?, ?, ?)"

	if err := s.db.ExecContext(ctx, query, )
}
