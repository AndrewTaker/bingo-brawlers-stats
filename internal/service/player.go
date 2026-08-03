package service

import (
	"bb/internal/store"
	"context"
)

type Service struct {
	store *store.Store
}

func NewService(s *store.Store) *Service {
	return &Service{&store.Store{}}
}

func (s *Service) CreateMatch(ctx context.Context, p api.CreateMatchRequest) error {
	var params store.CreateMatchParams
	params.PlayerOneID = p.PlayerOneID
	params.PlayerOnePoints = *p.PlayerOnePoints
	params.PlayerTwoID = p.PlayerTwoID
	params.PlayerTwoPoints = *p.PlayerTwoPoints
	params.WinnerID = p.WinnerID
	params.SeasonID = p.SeasonID
	params.PlayedAt = &p.PlayedAt
	params.WinCondition = p.WinCondition
	params.Duration = &p.Duration

	return s.store.CreateMatch(ctx, params)
}
