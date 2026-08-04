package service

import (
	"bb/internal/store"
	"context"
	"fmt"
)

type CreateSeasonParams struct {
	Number int
}

func (s *Service) CreateSeason(ctx context.Context, number int64) (int64, error) {
	id, err := s.store.CreateSeason(ctx, number)
	if err != nil {
		return 0, fmt.Errorf("service.CreateSeason: %w", err)
	}

	return id, nil
}

func (s *Service) GetSeason(ctx context.Context, id int64) (*store.Season, error) {
	return s.store.GetSeason(ctx, id)
}

func (s *Service) GetAllSeasons(ctx context.Context) ([]store.Season, error) {
	return s.store.GetAllSeasons(ctx)
}

func (s *Service) UpdateSeason(ctx context.Context, id, number int64) (*store.Season, error) {
	err := s.store.UpdateSeason(ctx, id, number)
	if err != nil {
		return nil, fmt.Errorf("service.UpdateSeason: %w", err)
	}

	return s.store.GetSeason(ctx, id)
}

func (s *Service) DeleteSeason(ctx context.Context, id int64) error {
	return s.store.DeleteSeason(ctx, id)
}
