package service

import (
	"bb/internal/store"
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
)

var validWinConditions = map[string]bool{"line": true, "majority": true}

const matchTimeLayout = "2006-01-02"

type CreateMatchParams struct {
	PlayerOneID  int64
	PlayerTwoID  int64
	WinnerID     *int64
	SeasonID     int64
	PlayedAt     *string
	WinCondition string
	GameType     string
	Duration     int
}

type UpdateMatchParams struct {
	ID           int64
	PlayerOneID  *int64
	PlayerTwoID  *int64
	WinnerID     *int64
	WinnerSet    bool
	SeasonID     *int64
	PlayedAt     *string
	WinCondition *string
	GameType     *string
	Duration     *int
}

func (s *Service) CreateMatch(ctx context.Context, p CreateMatchParams) (int64, error) {
	if p.PlayerOneID == p.PlayerTwoID {
		return 0, errors.New("players cannot compete against themselves")
	}
	if p.PlayerOneID <= 0 || p.PlayerTwoID <= 0 {
		return 0, errors.New("both player ids are required")
	}
	if p.WinnerID != nil && *p.WinnerID != p.PlayerOneID && *p.WinnerID != p.PlayerTwoID {
		return 0, errors.New("winner must be either player one or player two")
	}
	if p.SeasonID <= 0 {
		return 0, errors.New("season id is required")
	}

	if _, err := s.store.GetSeason(ctx, p.SeasonID); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return 0, errors.New("season not found")
		}
		return 0, fmt.Errorf("service.CreateMatch season: %w", err)
	}
	if _, err := s.store.GetPlayer(ctx, p.PlayerOneID); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return 0, errors.New("player one not found")
		}
		return 0, fmt.Errorf("service.CreateMatch player one: %w", err)
	}
	if _, err := s.store.GetPlayer(ctx, p.PlayerTwoID); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return 0, errors.New("player two not found")
		}
		return 0, fmt.Errorf("service.CreateMatch player two: %w", err)
	}

	winCondition := strings.TrimSpace(p.WinCondition)
	if !validWinConditions[winCondition] {
		return 0, errors.New("win condition must be 'line' or 'majority'")
	}
	gameType := strings.TrimSpace(p.GameType)
	if !validGameTypes[gameType] {
		return 0, errors.New("game type must be 'base_game' or 'dlc'")
	}
	if p.Duration < 0 {
		return 0, errors.New("duration cannot be negative")
	}

	playedAt, err := parsePlayedAt(p.PlayedAt)
	if err != nil {
		return 0, err
	}
	if playedAt == nil {
		now := time.Now()
		playedAt = &now
	}

	id, err := s.store.CreateMatch(ctx, store.CreateMatchParams{
		PlayerOneID:  p.PlayerOneID,
		PlayerTwoID:  p.PlayerTwoID,
		WinnerID:     p.WinnerID,
		SeasonID:     p.SeasonID,
		PlayedAt:     playedAt,
		WinCondition: winCondition,
		GameType:     gameType,
		Duration:     p.Duration,
	})
	if err != nil {
		return 0, fmt.Errorf("service.CreateMatch: %w", err)
	}

	if err := s.recomputeMatchPoints(ctx, id); err != nil {
		return 0, fmt.Errorf("service.CreateMatch recompute: %w", err)
	}

	return id, nil
}

func (s *Service) GetMatch(ctx context.Context, id int64) (*store.MatchJoin, error) {
	return s.store.GetMatch(ctx, id)
}

func (s *Service) GetAllMatches(ctx context.Context, limit, offset int) ([]store.MatchJoin, int, error) {
	matches, err := s.store.GetAllMatches(ctx, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("service.GetAllMatches: %w", err)
	}

	count, err := s.store.CountMatches(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("service.CountMatches: %w", err)
	}

	return matches, count, nil
}

func (s *Service) UpdateMatch(ctx context.Context, p UpdateMatchParams) (*store.MatchJoin, error) {
	current, err := s.store.GetMatch(ctx, p.ID)
	if err != nil {
		return nil, fmt.Errorf("service.UpdateMatch: %w", err)
	}

	playerOneID := current.PlayerOne.ID
	playerTwoID := current.PlayerTwo.ID
	if p.PlayerOneID != nil {
		playerOneID = *p.PlayerOneID
	}
	if p.PlayerTwoID != nil {
		playerTwoID = *p.PlayerTwoID
	}

	if playerOneID == playerTwoID {
		return nil, errors.New("players cannot compete against themselves")
	}
	if p.WinnerID != nil && *p.WinnerID != playerOneID && *p.WinnerID != playerTwoID {
		return nil, errors.New("winner must be either player one or player two")
	}
	if p.PlayerOneID != nil {
		if _, err := s.store.GetPlayer(ctx, *p.PlayerOneID); err != nil {
			if errors.Is(err, store.ErrNotFound) {
				return nil, errors.New("player one not found")
			}
			return nil, fmt.Errorf("service.UpdateMatch player one: %w", err)
		}
	}
	if p.PlayerTwoID != nil {
		if _, err := s.store.GetPlayer(ctx, *p.PlayerTwoID); err != nil {
			if errors.Is(err, store.ErrNotFound) {
				return nil, errors.New("player two not found")
			}
			return nil, fmt.Errorf("service.UpdateMatch player two: %w", err)
		}
	}
	if p.SeasonID != nil {
		if *p.SeasonID <= 0 {
			return nil, errors.New("season id is invalid")
		}
		if _, err := s.store.GetSeason(ctx, *p.SeasonID); err != nil {
			if errors.Is(err, store.ErrNotFound) {
				return nil, errors.New("season not found")
			}
			return nil, fmt.Errorf("service.UpdateMatch season: %w", err)
		}
	}
	if p.WinCondition != nil {
		winCondition := strings.TrimSpace(*p.WinCondition)
		if !validWinConditions[winCondition] {
			return nil, errors.New("win condition must be 'line' or 'majority'")
		}
		p.WinCondition = &winCondition
	}
	if p.GameType != nil {
		gameType := strings.TrimSpace(*p.GameType)
		if !validGameTypes[gameType] {
			return nil, errors.New("game type must be 'base_game' or 'dlc'")
		}
		p.GameType = &gameType
	}
	if p.Duration != nil && *p.Duration < 0 {
		return nil, errors.New("duration cannot be negative")
	}

	playedAt, err := parsePlayedAt(p.PlayedAt)
	if err != nil {
		return nil, err
	}

	err = s.store.UpdateMatch(ctx, store.UpdateMatchParams{
		ID:           p.ID,
		PlayerOneID:  p.PlayerOneID,
		PlayerTwoID:  p.PlayerTwoID,
		WinnerID:     p.WinnerID,
		WinnerSet:    p.WinnerSet,
		SeasonID:     p.SeasonID,
		PlayedAt:     playedAt,
		WinCondition: p.WinCondition,
		GameType:     p.GameType,
		Duration:     p.Duration,
	})
	if err != nil {
		return nil, fmt.Errorf("service.UpdateMatch: %w", err)
	}

	if p.PlayerOneID != nil || p.PlayerTwoID != nil {
		if err := s.recomputeMatchPoints(ctx, p.ID); err != nil {
			return nil, fmt.Errorf("service.UpdateMatch recompute: %w", err)
		}
	}

	return s.store.GetMatch(ctx, p.ID)
}

func (s *Service) DeleteMatch(ctx context.Context, id int64) error {
	return s.store.DeleteMatch(ctx, id)
}

func (s *Service) recomputeMatchPoints(ctx context.Context, matchID int64) error {
	match, err := s.store.GetMatch(ctx, matchID)
	if err != nil {
		return err
	}

	counts, err := s.store.CountScoresByPlayer(ctx, matchID)
	if err != nil {
		return err
	}

	return s.store.UpdateMatchPoints(ctx, matchID, counts[match.PlayerOne.ID], counts[match.PlayerTwo.ID])
}

func parsePlayedAt(playedAt *string) (*time.Time, error) {
	if playedAt == nil {
		return nil, nil
	}

	value := strings.TrimSpace(*playedAt)
	if value == "" {
		return nil, nil
	}

	t, err := time.Parse(matchTimeLayout, value)
	if err != nil {
		return nil, errors.New("played_at must be formatted as 'YYYY-MM-DD'")
	}

	return &t, nil
}
