package store

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	_ "modernc.org/sqlite"
)

type Store struct {
	db *sql.DB
}

type dbPlayer struct {
	ID        int
	Name      string
	TwitchUrl string
	Country   string
}

type dbSquare struct {
	ID       int
	Name     string
	GameType string
}

type dbSeason struct {
	ID     int
	Number string
}

type dbMatch struct {
	ID              int
	PlayerOneID     int
	PlayerOnePoints int
	PlayerTwoID     int
	PlayerTwoPoints int
	WinnerID        int
	SeasonID        int
	PlayedAt        time.Time
	WinCondition    string
	Duration        int
}

type dbMatchJoin struct {
	ID            int
	PlayerOne     dbPlayer
	PlayOnePoints int
	PlayerTwo     dbPlayer
	PlayTwoPoints int
	Winner        dbPlayer
	Season        dbSeason
	PlayedAt      time.Time
	WinCondition  string
	Duration      int
}

type dbScore struct {
	ID        int
	MatchID   int
	PlayerID  int
	SquareID  int
	Timestamp int
}

type dbScoreJoin struct {
	ID        int
	Match     dbMatchJoin
	Player    dbPlayer
	Square    dbSquare
	Timestamp int
}

type CreateMatchParams struct {
	PlayerOneID     int
	PlayerOnePoints int
	PlayerTwoID     int
	PlayerTwoPoints int
	WinnerID        *int
	SeasonID        int
	PlayedAt        *time.Time
	WinCondition    *string
	Duration        *int
}

func NewStore(dbPath string) (*Store, error) {
	dsn := fmt.Sprintf("%s?_pragma=foreign_keys(1)&_pragma=journal_mode(WAL)", dbPath)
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
		name TEXT NOT NULL,
		twitch_url TEXT,
		country TEXT -- two letters iso 3166-1 alpha 2
	);

	CREATE TABLE IF NOT EXISTS season (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		number INTEGER NOT NULL
	);

	CREATE TABLE IF NOT EXISTS square (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		game_type TEXT NOT NULL CHECK (game in ('base_game', 'dlc'))
	);

	CREATE TABLE IF NOT EXISTS match (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		player_one_id INTEGER NOT NULL,
		player_one_points INTEGER DEFAULT 0,
		player_two_id INTEGER NOT NULL,
		player_two_points INTEGER DEFAULT 0,
		winner_id INTEGER,
		season_id INTEGER NOT NULL,
		played_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		win_condition TEXT CHECK (win_condition in ('line', 'majority')),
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
		timestamp INTEGER NOT NULL -- seconds since timer start,

		FOREIGN KEY (match_id) REFERENCES match(id) ON DELETE CASCADE,
		FOREIGN KEY (player_id) REFERENCES player(id) ON DELETE CASCADE,
		FOREIGN KEY (square_id) REFERENCES square(id) ON DELETE CASCADE,

		UNIQUE (match_id, player_id, square_id)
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

func (s *Store) GetAllPlayers(ctx context.Context) ([]dbPlayer, error) {
	var players []dbPlayer

	query := "SELECT id, name, country FROM player"

	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var player dbPlayer
		if err := rows.Scan(&player.ID, &player.Name, &player.Country); err != nil {
			return nil, err
		}
		players = append(players, player)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return players, nil
}

func (s *Store) GetAllSquares(ctx context.Context, limit, offset int) ([]dbSquare, error) {
	var squares []dbSquare

	query := "SELECT id, name, game_type FROM square ORDER BY id LIMIT ? OFFSET ?"

	rows, err := s.db.QueryContext(ctx, query, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var square dbSquare
		if err := rows.Scan(&square.ID, &square.Name, &square.GameType); err != nil {
			return nil, err
		}
		squares = append(squares, square)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return squares, nil
}

func (s *Store) CountSquares(ctx context.Context) (int, error) {
	var count int

	if err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM square").Scan(&count); err != nil {
		return 0, err
	}

	return count, nil
}

func (s *Store) GetAllSeasons(ctx context.Context) ([]dbSeason, error) {
	var seasons []dbSeason

	query := "SELECT id, number FROM season ORDER BY id"

	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var season dbSeason
		if err := rows.Scan(&season.ID, &season.Number); err != nil {
			return nil, err
		}
		seasons = append(seasons, season)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return seasons, nil
}

func (s *Store) CreateMatch(ctx context.Context, p CreateMatchParams) error {
	query := `
	INSERT INTO match (player_one_id, player_one_points, player_two_id, player_two_points, winner_id, season_id, played_at, win_condition, duration)
	VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
	`

	if _, err := s.db.ExecContext(
		ctx,
		query,
		p.PlayerOneID,
		p.PlayerOnePoints,
		p.PlayerTwoID,
		p.PlayerTwoPoints,
		p.WinnerID,
		p.SeasonID,
		p.PlayedAt,
		p.WinCondition,
		p.Duration,
	); err != nil {
		return err
	}

	return nil
}

func (s *Store) CountMatches(ctx context.Context) (int, error) {
	var count int

	if err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM match").Scan(&count); err != nil {
		return 0, err
	}

	return count, nil
}

func (s *Store) GetMatchesJoined(ctx context.Context, limit, offset int) ([]dbMatchJoin, error) {
	query := `
	SELECT
		m.id,
		p1.id, p1.name,
		p2.id, p2.name,
		COALESCE(w.id, 0), COALESCE(w.name, ''),
		s.id, CAST(s.number AS TEXT)
	FROM match m
	JOIN player p1 ON m.player_one_id = p1.id
	JOIN player p2 ON m.player_two_id = p2.id
	LEFT JOIN player w ON m.winner_id = w.id
	JOIN season s ON m.season_id = s.id
	ORDER BY m.id DESC
	LIMIT ? OFFSET ?
	`

	rows, err := s.db.QueryContext(ctx, query, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("query matches: %w", err)
	}
	defer rows.Close()

	var matches []dbMatchJoin
	for rows.Next() {
		var m dbMatchJoin
		err := rows.Scan(
			&m.ID,
			&m.PlayerOne.ID, &m.PlayerOne.Name,
			&m.PlayerTwo.ID, &m.PlayerTwo.Name,
			&m.Winner.ID, &m.Winner.Name,
			&m.Season.ID, &m.Season.Number,
		)
		if err != nil {
			return nil, fmt.Errorf("scan match row: %w", err)
		}
		matches = append(matches, m)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return matches, nil
}
