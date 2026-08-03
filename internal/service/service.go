package service

import (
	"bb/internal/store"
	"errors"
	"fmt"
)

type Service struct {
	store *store.Store
}

func NewService(s *store.Store) *Service {
	return &Service{&store.Store{}}
}

func TimeToSeconds(s string) (int, error) {
	var h, m, sec int
	n, err := fmt.Sscanf(s, "%d:%d:%d", &h, &m, &sec)
	if err != nil || n != 3 {
		return 0, fmt.Errorf("invalid time format %q: expected HH:MM:SS", s)
	}
	if m < 0 || m > 59 || sec < 0 || sec > 59 || h < 0 {
		return 0, errors.New("time components out of bounds")
	}

	return h*3600 + m*60 + sec, nil
}

func SecondsToTime(totalSeconds int) string {
	if totalSeconds < 0 {
		totalSeconds = 0
	}

	h := totalSeconds / 3600
	m := (totalSeconds % 3600) / 60
	s := totalSeconds % 60

	return fmt.Sprintf("%02d:%02d:%02d", h, m, s)
}
