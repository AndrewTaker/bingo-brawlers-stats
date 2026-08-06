package service

import (
	"bb/internal/store"
	"context"
	"errors"
	"fmt"
	"strings"

	"golang.org/x/crypto/bcrypt"
)

type CreateUserParams struct {
	Username    string
	Password    string
	IsSuperuser bool
}

func (s *Service) CreateUser(ctx context.Context, p CreateUserParams) (*store.User, error) {
	username := strings.TrimSpace(p.Username)
	if len(username) < 3 {
		return nil, errors.New("username must be at least 3 characters")
	}
	if len(p.Password) < 6 {
		return nil, errors.New("password must be at least 6 characters")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(p.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("service.CreateUser hash: %w", err)
	}

	id, err := s.store.CreateUser(ctx, store.User{
		Username:     username,
		PasswordHash: string(hash),
		IsSuperuser:  p.IsSuperuser,
	})
	if err != nil {
		return nil, err
	}

	return s.store.GetUserByID(ctx, id)
}

// UpsertUser creates the user, or updates the password/superuser flag if the
// username already exists. Used for seeding.
func (s *Service) UpsertUser(ctx context.Context, p CreateUserParams) (*store.User, error) {
	username := strings.TrimSpace(p.Username)
	if len(username) < 3 {
		return nil, errors.New("username must be at least 3 characters")
	}
	if len(p.Password) < 6 {
		return nil, errors.New("password must be at least 6 characters")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(p.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("service.UpsertUser hash: %w", err)
	}

	return s.store.UpsertUser(ctx, store.User{
		Username:     username,
		PasswordHash: string(hash),
		IsSuperuser:  p.IsSuperuser,
	})
}

func (s *Service) LoginUser(ctx context.Context, username, password string) (*store.User, error) {
	user, err := s.store.GetUserByUsername(ctx, strings.TrimSpace(username))
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return nil, errors.New("invalid username or password")
		}
		return nil, fmt.Errorf("service.LoginUser: %w", err)
	}

	if bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)) != nil {
		return nil, errors.New("invalid username or password")
	}

	return user, nil
}

func (s *Service) GetAllUsers(ctx context.Context) ([]store.User, error) {
	return s.store.GetAllUsers(ctx)
}

func (s *Service) GetUserByID(ctx context.Context, id int64) (*store.User, error) {
	return s.store.GetUserByID(ctx, id)
}

// BootstrapSuperuser creates the initial superuser on startup if none exists.
// It is a no-op when username/password are empty or a superuser already exists.
func (s *Service) BootstrapSuperuser(ctx context.Context, username, password string) error {
	if strings.TrimSpace(username) == "" || password == "" {
		return nil
	}

	count, err := s.store.CountSuperusers(ctx)
	if err != nil {
		return fmt.Errorf("service.BootstrapSuperuser: %w", err)
	}
	if count > 0 {
		return nil
	}

	_, err = s.CreateUser(ctx, CreateUserParams{
		Username:    username,
		Password:    password,
		IsSuperuser: true,
	})
	if err != nil && !errors.Is(err, store.ErrUsernameTaken) {
		return fmt.Errorf("service.BootstrapSuperuser: %w", err)
	}

	return nil
}
