package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
)

var ErrUsernameTaken = errors.New("username already taken")

type User struct {
	ID           int64
	Username     string
	PasswordHash string
	IsSuperuser  bool
	CreatedAt    string
}

func isUniqueViolation(err error) bool {
	return err != nil && strings.Contains(err.Error(), "UNIQUE constraint failed")
}

func (s *Store) CreateUser(ctx context.Context, u User) (int64, error) {
	query := "INSERT INTO app_user (username, password_hash, is_superuser) VALUES (?, ?, ?) RETURNING id"

	var id int64
	err := s.db.QueryRowContext(ctx, query, u.Username, u.PasswordHash, u.IsSuperuser).Scan(&id)
	if err != nil {
		if isUniqueViolation(err) {
			return 0, ErrUsernameTaken
		}
		return 0, fmt.Errorf("store.CreateUser err: %w", err)
	}

	return id, nil
}

func (s *Store) UpsertUser(ctx context.Context, u User) (*User, error) {
	query := `
		INSERT INTO app_user (username, password_hash, is_superuser)
		VALUES (?, ?, ?)
		ON CONFLICT (username) DO UPDATE SET
			password_hash = excluded.password_hash,
			is_superuser = excluded.is_superuser
		RETURNING id`

	var id int64
	err := s.db.QueryRowContext(ctx, query, u.Username, u.PasswordHash, u.IsSuperuser).Scan(&id)
	if err != nil {
		return nil, fmt.Errorf("store.UpsertUser err: %w", err)
	}

	return s.GetUserByID(ctx, id)
}

func (s *Store) GetUserByUsername(ctx context.Context, username string) (*User, error) {
	return s.getUser(ctx, "username = ?", username)
}

func (s *Store) GetUserByID(ctx context.Context, id int64) (*User, error) {
	return s.getUser(ctx, "id = ?", id)
}

func (s *Store) getUser(ctx context.Context, where string, arg any) (*User, error) {
	var u User

	query := "SELECT id, username, password_hash, is_superuser, created_at FROM app_user WHERE " + where

	err := s.db.QueryRowContext(ctx, query, arg).Scan(
		&u.ID,
		&u.Username,
		&u.PasswordHash,
		&u.IsSuperuser,
		&u.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("store.getUser err: %w", err)
	}

	return &u, nil
}

func (s *Store) GetAllUsers(ctx context.Context) ([]User, error) {
	users := make([]User, 0)

	query := "SELECT id, username, password_hash, is_superuser, created_at FROM app_user ORDER BY username"

	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var u User
		if err := rows.Scan(&u.ID, &u.Username, &u.PasswordHash, &u.IsSuperuser, &u.CreatedAt); err != nil {
			return nil, err
		}
		users = append(users, u)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return users, nil
}

func (s *Store) CountSuperusers(ctx context.Context) (int, error) {
	var count int

	if err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM app_user WHERE is_superuser = 1").Scan(&count); err != nil {
		return 0, err
	}

	return count, nil
}
