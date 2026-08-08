package service

import (
	"bb/internal/store"
	"context"
	"errors"
	"fmt"
	"strings"
)

type CreateScoreParams struct {
	MatchID   int64
	PlayerID  int64
	SquareID  int64
	Timestamp int
}

type UpdateScoreParams struct {
	ID        int64
	PlayerID  *int64
	SquareID  *int64
	Timestamp *int
}

func (s *Service) CreateScore(ctx context.Context, p CreateScoreParams) (int64, error) {
	if p.MatchID <= 0 {
		return 0, errors.New("match id is required")
	}
	if p.PlayerID <= 0 {
		return 0, errors.New("player id is required")
	}
	if p.SquareID <= 0 {
		return 0, errors.New("square id is required")
	}
	if p.Timestamp < 0 {
		return 0, errors.New("timestamp cannot be negative")
	}

	match, err := s.store.GetMatch(ctx, p.MatchID)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return 0, errors.New("match not found")
		}
		return 0, fmt.Errorf("service.CreateScore match: %w", err)
	}

	if p.PlayerID != match.PlayerOne.ID && p.PlayerID != match.PlayerTwo.ID {
		return 0, errors.New("player does not participate in this match")
	}

	if _, err := s.store.GetSquare(ctx, p.SquareID); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return 0, errors.New("square not found")
		}
		return 0, fmt.Errorf("service.CreateScore square: %w", err)
	}

	if err := s.ensureSquareMatchesMatch(ctx, p.MatchID, p.SquareID); err != nil {
		return 0, err
	}

	id, err := s.store.CreateScore(ctx, store.Score{
		MatchID:   p.MatchID,
		PlayerID:  p.PlayerID,
		SquareID:  p.SquareID,
		Timestamp: p.Timestamp,
	})
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE constraint failed") {
			return 0, errors.New("this square has already been scored for this player in this match")
		}
		return 0, fmt.Errorf("service.CreateScore: %w", err)
	}

	if err := s.recomputeMatchPoints(ctx, p.MatchID); err != nil {
		return 0, fmt.Errorf("service.CreateScore recompute: %w", err)
	}

	return id, nil
}

func (s *Service) GetScore(ctx context.Context, id int64) (*store.ScoreJoin, error) {
	return s.store.GetScore(ctx, id)
}

func (s *Service) GetAllScores(ctx context.Context, matchID *int64, limit, offset int) ([]store.ScoreJoin, int, error) {
	scores, err := s.store.GetAllScores(ctx, matchID, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("service.GetAllScores: %w", err)
	}

	count, err := s.store.CountScores(ctx, matchID)
	if err != nil {
		return nil, 0, fmt.Errorf("service.CountScores: %w", err)
	}

	return scores, count, nil
}

func (s *Service) UpdateScore(ctx context.Context, p UpdateScoreParams) (*store.ScoreJoin, error) {
	current, err := s.store.GetScore(ctx, p.ID)
	if err != nil {
		return nil, fmt.Errorf("service.UpdateScore: %w", err)
	}

	if p.PlayerID != nil {
		if *p.PlayerID <= 0 {
			return nil, errors.New("player id is invalid")
		}
		match, err := s.store.GetMatch(ctx, current.MatchID)
		if err != nil {
			return nil, fmt.Errorf("service.UpdateScore match: %w", err)
		}
		if *p.PlayerID != match.PlayerOne.ID && *p.PlayerID != match.PlayerTwo.ID {
			return nil, errors.New("player does not participate in this match")
		}
	}
	if p.SquareID != nil {
		if *p.SquareID <= 0 {
			return nil, errors.New("square id is invalid")
		}
		if _, err := s.store.GetSquare(ctx, *p.SquareID); err != nil {
			if errors.Is(err, store.ErrNotFound) {
				return nil, errors.New("square not found")
			}
			return nil, fmt.Errorf("service.UpdateScore square: %w", err)
		}
		if err := s.ensureSquareMatchesMatch(ctx, current.MatchID, *p.SquareID); err != nil {
			return nil, err
		}
	}
	if p.Timestamp != nil && *p.Timestamp < 0 {
		return nil, errors.New("timestamp cannot be negative")
	}

	err = s.store.UpdateScore(ctx, store.UpdateScoreParams{
		ID:        p.ID,
		PlayerID:  p.PlayerID,
		SquareID:  p.SquareID,
		Timestamp: p.Timestamp,
	})
	if err != nil {
		return nil, fmt.Errorf("service.UpdateScore: %w", err)
	}

	if p.PlayerID != nil {
		if err := s.recomputeMatchPoints(ctx, current.MatchID); err != nil {
			return nil, fmt.Errorf("service.UpdateScore recompute: %w", err)
		}
	}

	return s.store.GetScore(ctx, p.ID)
}

func (s *Service) ensureSquareMatchesMatch(ctx context.Context, matchID, squareID int64) error {
	match, err := s.store.GetMatch(ctx, matchID)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return errors.New("match not found")
		}
		return fmt.Errorf("service.ensureSquareMatchesMatch match: %w", err)
	}
	square, err := s.store.GetSquare(ctx, squareID)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return errors.New("square not found")
		}
		return fmt.Errorf("service.ensureSquareMatchesMatch square: %w", err)
	}
	if square.GameType != match.GameType {
		return errors.New("square game type must match the match's game type")
	}
	return nil
}

func (s *Service) DeleteScore(ctx context.Context, id int64) error {
	score, err := s.store.GetScore(ctx, id)
	if err != nil {
		return err
	}

	if err := s.store.DeleteScore(ctx, id); err != nil {
		return err
	}

	return s.recomputeMatchPoints(ctx, score.MatchID)
}
