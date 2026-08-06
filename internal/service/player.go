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

type UpdatePlayerParams struct {
	ID        int64
	Name      *string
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

func (s *Service) GetPlayer(ctx context.Context, id int64) (*store.Player, error) {
	return s.store.GetPlayer(ctx, id)
}

func (s *Service) GetAllPlayers(ctx context.Context, limit, offset int) ([]store.Player, int, error) {
	players, err := s.store.GetAllPlayers(ctx, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("service.GetAllPlayers: %w", err)
	}

	count, err := s.store.CountPlayers(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("service.CountPlayers: %w", err)
	}

	return players, count, nil
}

func (s *Service) UpdatePlayer(ctx context.Context, p UpdatePlayerParams) (*store.Player, error) {
	if p.Name != nil {
		name := strings.TrimSpace(*p.Name)
		if name == "" {
			return nil, errors.New("player name cannot be empty")
		}
		p.Name = &name
	}

	if p.Country != nil && *p.Country != "" {
		c := strings.ToUpper(strings.TrimSpace(*p.Country))
		if len(c) != 2 {
			return nil, errors.New("country code must be ISO 3166-1 alpha-2 (2 letters)")
		}
		p.Country = &c
	}

	err := s.store.UpdatePlayer(ctx, store.UpdatePlayerParams{
		ID:        p.ID,
		Name:      p.Name,
		TwitchUrl: p.TwitchUrl,
		Country:   p.Country,
	})
	if err != nil {
		return nil, fmt.Errorf("service.UpdatePlayer: %w", err)
	}

	return s.store.GetPlayer(ctx, p.ID)
}

func (s *Service) DeletePlayer(ctx context.Context, id int64) error {
	return s.store.DeletePlayer(ctx, id)
}
