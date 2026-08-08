package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	_ "modernc.org/sqlite"
)

var (
	ErrNotFound            = errors.New("not found")
	ErrInternalServerError = errors.New("internal server error")
)

type Store struct {
	db *sql.DB
}

func NewStore(dbPath string) (*Store, error) {
	dsn := fmt.Sprintf("%s?_pragma=foreign_keys(1)&_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)", dbPath)
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open db: %w", err)
	}

	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	db.SetConnMaxLifetime(time.Hour)

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		return nil, fmt.Errorf("ping db: %w", err)
	}

	s := &Store{db: db}

	if err := s.initSchema(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("init schema: %w", err)
	}

	return s, nil
}

func (s *Store) initSchema(ctx context.Context) error {
	query := `
	CREATE TABLE IF NOT EXISTS player (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT UNIQUE NOT NULL,
		twitch_url TEXT UNIQUE,
		country TEXT -- two letters iso 3166-1 alpha 2
	);

	CREATE TABLE IF NOT EXISTS season (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		number INTEGER UNIQUE NOT NULL
	);

	CREATE TABLE IF NOT EXISTS square (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		game_type TEXT NOT NULL CHECK (game_type in ('base_game', 'dlc'))
	);

	CREATE TABLE IF NOT EXISTS match (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		player_one_id INTEGER NOT NULL,
		player_one_points INTEGER DEFAULT 0,
		player_two_id INTEGER NOT NULL,
		player_two_points INTEGER DEFAULT 0,
		winner_id INTEGER,
		season_id INTEGER NOT NULL,
		played_at DATE DEFAULT CURRENT_DATE,
		win_condition TEXT CHECK (win_condition in ('line', 'majority')),
		game_type TEXT NOT NULL CHECK (game_type in ('base_game', 'dlc')),
		duration INTEGER DEFAULT 0,

		FOREIGN KEY (player_one_id) REFERENCES player(id) ON DELETE CASCADE,
		FOREIGN KEY (player_two_id) REFERENCES player(id) ON DELETE CASCADE,
		FOREIGN KEY (winner_id) REFERENCES player(id) ON DELETE CASCADE,
		FOREIGN KEY (season_id) REFERENCES season(id) ON DELETE CASCADE
	);

	CREATE TABLE IF NOT EXISTS score (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		match_id INTEGER NOT NULL,
		player_id INTEGER NOT NULL,
		square_id INTEGER NOT NULL,
		timestamp INTEGER NOT NULL, -- seconds since timer start

		FOREIGN KEY (match_id) REFERENCES match(id) ON DELETE CASCADE,
		FOREIGN KEY (player_id) REFERENCES player(id) ON DELETE CASCADE,
		FOREIGN KEY (square_id) REFERENCES square(id) ON DELETE CASCADE,

		UNIQUE (match_id, player_id, square_id)
	);

	CREATE TABLE IF NOT EXISTS app_user (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		username TEXT UNIQUE NOT NULL,
		password_hash TEXT NOT NULL,
		is_superuser INTEGER NOT NULL DEFAULT 0,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);
	`

	_, err := s.db.ExecContext(ctx, query)
	if err != nil {
		return fmt.Errorf("exec schema: %w", err)
	}

	return nil
}

func (s *Store) Close() error {
	return s.db.Close()
}
