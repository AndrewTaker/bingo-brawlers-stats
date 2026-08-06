package service

import (
	"bb/internal/store"
	"context"
	"errors"
	"fmt"
	"strings"
)

var validGameTypes = map[string]bool{"base_game": true, "dlc": true}

type CreateSquareParams struct {
	Name     string
	GameType string
}

type UpdateSquareParams struct {
	ID       int64
	Name     *string
	GameType *string
}

func (s *Service) CreateSquare(ctx context.Context, p CreateSquareParams) (int64, error) {
	name := strings.TrimSpace(p.Name)
	if name == "" {
		return 0, errors.New("square name cannot be empty")
	}

	gameType := strings.TrimSpace(p.GameType)
	if !validGameTypes[gameType] {
		return 0, errors.New("game type must be 'base_game' or 'dlc'")
	}

	id, err := s.store.CreateSquare(ctx, store.Square{
		Name:     name,
		GameType: gameType,
	})
	if err != nil {
		return 0, fmt.Errorf("service.CreateSquare: %w", err)
	}

	return id, nil
}

func (s *Service) GetSquare(ctx context.Context, id int64) (*store.Square, error) {
	return s.store.GetSquare(ctx, id)
}

func (s *Service) GetAllSquares(ctx context.Context, limit, offset int) ([]store.Square, int, error) {
	squares, err := s.store.GetAllSquares(ctx, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("service.GetAllSquares: %w", err)
	}

	count, err := s.store.CountSquares(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("service.CountSquares: %w", err)
	}

	return squares, count, nil
}

func (s *Service) UpdateSquare(ctx context.Context, p UpdateSquareParams) (*store.Square, error) {
	if p.Name != nil {
		name := strings.TrimSpace(*p.Name)
		if name == "" {
			return nil, errors.New("square name cannot be empty")
		}
		p.Name = &name
	}

	if p.GameType != nil {
		gameType := strings.TrimSpace(*p.GameType)
		if !validGameTypes[gameType] {
			return nil, errors.New("game type must be 'base_game' or 'dlc'")
		}
		p.GameType = &gameType
	}

	err := s.store.UpdateSquare(ctx, store.UpdateSquareParams{
		ID:       p.ID,
		Name:     p.Name,
		GameType: p.GameType,
	})
	if err != nil {
		return nil, fmt.Errorf("service.UpdateSquare: %w", err)
	}

	return s.store.GetSquare(ctx, p.ID)
}

func (s *Service) DeleteSquare(ctx context.Context, id int64) error {
	return s.store.DeleteSquare(ctx, id)
}
