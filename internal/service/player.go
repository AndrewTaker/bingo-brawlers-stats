package service

import (
	"bb/internal/store"
	"context"
	"errors"
	"fmt"
	"strings"
)

type CreatePlayerParams struct {
	Name      string
	TwitchUrl *string
	Country   *string
}

func (s *Service) CreatePlayer(ctx context.Context, p CreatePlayerParams) (int64, error) {
	name := strings.TrimSpace(p.Name)
	if name == "" {
		return 0, errors.New("player name cannot be empty")
	}

	if p.Country != nil {
		c := strings.ToUpper(strings.TrimSpace(*p.Country))
		if len(c) != 2 {
			return 0, errors.New("country code must be ISO 3166-1 alpha-2 (2 letters)")
		}
		p.Country = &c
	}

	id, err := s.store.CreatePlayer(ctx, store.Player{
		Name:      name,
		TwitchUrl: p.TwitchUrl,
		Country:   p.Country,
	})
	if err != nil {
		return 0, fmt.Errorf("service.CreatePlayer: %w", err)
	}

	return id, nil
}
