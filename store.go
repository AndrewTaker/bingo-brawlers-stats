package main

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

type DBPlayer struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type DBSquare struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	Game string `json:"game"`
}

type DBSeason struct {
	ID     int    `json:"id"`
	Number string `json:"number"`
}

type DBMatch struct {
	ID        int `json:"id"`
	PlayerOne int `json:"player_one"`
	PlayerTwo int `json:"player_two"`
	Winner    int `json:"winner"`
	Season    int `json:"season"`
}

type DBMatchJoin struct {
	ID        int      `json:"id"`
	PlayerOne DBPlayer `json:"player_one"`
	PlayerTwo DBPlayer `json:"player_two"`
	Winner    DBPlayer `json:"winner"`
	Season    DBSeason `json:"season"`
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
		name TEXT NOT NULL
	);

	CREATE TABLE IF NOT EXISTS season (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		number INTEGER NOT NULL
	);

	CREATE TABLE IF NOT EXISTS square (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		game TEXT NOT NULL
	);

	CREATE TABLE IF NOT EXISTS match (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		player_one_id INTEGER NOT NULL,
		player_two_id INTEGER NOT NULL,
		winner_id INTEGER,
		season_id INTEGER NOT NULL,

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
		timestamp INTEGER NOT NULL,

		FOREIGN KEY (match_id) REFERENCES match(id) ON DELETE CASCADE,
		FOREIGN KEY (player_id) REFERENCES player(id) ON DELETE CASCADE,
		FOREIGN KEY (square_id) REFERENCES square(id) ON DELETE CASCADE
	);

	INSERT INTO player (name) VALUES
		('Parkenharbor'),
		('LilAggy'),
		('Blanxz'),
		('Ironyeu'),
		('Nuclearpastatom'),
		('Greytheerror'),
		('Gustafgabel'),
		('Twistiet'),
		('Vswed'),
		('Romainjacques'),
		('Raydans'),
		('Seriouschallenges');

	INSERT INTO square (name, game) VALUES
		-- Base Game (0 - 99 expanded)
		('Kill Godrick while Summoning Nepheli Loux', 'base game'),
		('Kill Rennala after she Summons 4 Spirits', 'base game'),
		('Kill Radahn without Status Effects and Summons', 'base game'),
		('Kill Morgott', 'base game'),
		('Kill Rykard', 'base game'),
		('Kill an Ancestor Spirit', 'base game'),
		('Kill Magma Wyrm Makar', 'base game'),
		('Kill Mohg, Lord of Blood', 'base game'),
		('Kill Margit with 6+ Parries', 'base game'),
		('Kill Margit with a +0 Weapon Only', 'base game'),
		('Kill Leonine Misbegotten', 'base game'),
		('Kill 1 Unique Red Wolf', 'base game'),
		('Kill 2 Unique Red Wolves', 'base game'),
		('Kill 3 Unique Red Wolves', 'base game'),
		('Kill Godskin Noble (Volcano Manor) without Status Effects', 'base game'),
		('Kill a Godskin Apostle', 'base game'),
		('Kill Godfrey (Gold Spirit)', 'base game'),
		('Kill Valiant Gargoyles', 'base game'),
		('Kill 3 Unique Gargoyles/BBK', 'base game'),
		('Kill 4 Unique Gargoyles/BBK', 'base game'),
		('Kill Fia''s Champions', 'base game'),
		('Kill Mohg, the Omen', 'base game'),
		('Kill Loretta (Blue Spirit)', 'base game'),
		('Kill Commander O''Neil', 'base game'),
		('Kill Grafted Scion (Chapel)', 'base game'),
		('Kill Soldier of Godrick with Bare Fists Only', 'base game'),
		('Kill Tree Sentinel (Limgrave) with a +0 Weapon Only', 'base game'),
		('Kill Agheel with a +0 Weapon Only', 'base game'),
		('Kill Tree Sentinel Duo', 'base game'),
		('Kill Crucible Knight and Misbegotten Warrior Duo', 'base game'),
		('Kill Elemer of the Briar', 'base game'),
		('Kill Putrid Crystalian Trio Boss', 'base game'),
		('Kill Wormface', 'base game'),
		('Kill Darriwil while Summoning Blaidd', 'base game'),
		('Kill Greyoll without Status Effects', 'base game'),
		('Kill 3 Bosses with "God" in their name', 'base game'),
		('Kill 4 Bosses with "God" in their name', 'base game'),
		('Kill a Dragonkin Soldier Boss', 'base game'),
		('Kill 1 Magma Wyrm', 'base game'),
		('Kill 2 Magma Wyrms', 'base game'),
		('Kill 3 Magma Wyrms', 'base game'),
		('Kill 1 Fallingstar Beast', 'base game'),
		('Kill 2 Fallingstar Beasts', 'base game'),
		('Kill a Black Blade Kindred', 'base game'),
		('Kill 1 Omenkiller Boss', 'base game'),
		('Kill 2 Omenkiller Bosses', 'base game'),
		('Kill 2 Deathbirds and 1 Death Rite Bird', 'base game'),
		('Kill 2 Unique Cemetery Shades', 'base game'),
		('Kill 3 Unique Cemetery Shades', 'base game'),
		('Kill 2 Unique Abductor Virgins', 'base game'),
		('Kill 3 Unique Abductor Virgins', 'base game'),
		('Kill 2 Misbegotten Bosses', 'base game'),
		('Kill 3 Misbegotten Bosses', 'base game'),
		('Kill 2 Unique Watchdogs', 'base game'),
		('Kill 3 Unique Watchdogs', 'base game'),
		('Kill 4 Unique Watchdogs', 'base game'),
		('Kill 1 Duelist Boss', 'base game'),
		('Kill 2 Duelist Bosses', 'base game'),
		('Kill 2 Unique Black Knife Assassins', 'base game'),
		('Kill 3 Unique Black Knife Assassins', 'base game'),
		('Kill 4 Unique Black Knife Assassins', 'base game'),
		('Kill 2 Unique Crucible Knights', 'base game'),
		('Kill 3 Unique Crucible Knights', 'base game'),
		('Kill 4 Unique Crucible Knights', 'base game'),
		('Kill 3 Dragon Heart Bosses', 'base game'),
		('Kill 4 Dragon Heart Bosses', 'base game'),
		('Kill 2 Unique Erdtree or Putrid Avatars', 'base game'),
		('Kill 3 Unique Erdtree or Putrid Avatars', 'base game'),
		('Kill 4 Unique Erdtree or Putrid Avatars', 'base game'),
		('Kill 2 Unique Night''s Cavalry', 'base game'),
		('Kill 3 Unique Night''s Cavalry', 'base game'),
		('Kill 4 Unique Night''s Cavalry', 'base game'),
		('Kill 2 Unique Tibia Mariners', 'base game'),
		('Kill 3 Unique Tibia Mariners', 'base game'),
		('Kill 4 Unique Tibia Mariners', 'base game'),
		('Kill 2 Bell Bearing Hunters', 'base game'),
		('Kill 3 Bell Bearing Hunters', 'base game'),
		('Kill 4 Bell Bearing Hunters', 'base game'),
		('Kill 3 Duo/Trio Bosses', 'base game'),
		('Kill 5 Bosses that Ride a Horse', 'base game'),
		('Kill 5 Bosses with "Tree" in their name', 'base game'),
		('Kill a Remembrance Boss Hitless', 'base game'),
		('Kill a Remembrance Boss with Whips Only', 'base game'),
		('Kill a Remembrance Boss with Daggers Only', 'base game'),
		('Kill a Remembrance Boss with Bows Only', 'base game'),
		('Kill a Remembrance Boss with Sorceries Only', 'base game'),
		('Kill a Remembrance Boss with Incantations Only', 'base game'),
		('Kill a Remembrance Boss with Remembrance Weapons Only', 'base game'),
		('Finish off a Boss with the Explosive Physick', 'base game'),
		('Kill 4 Bosses in Limgrave / Weeping', 'base game'),
		('Kill 5 Bosses in Limgrave / Weeping', 'base game'),
		('Kill 6 Bosses in Limgrave / Weeping', 'base game'),
		('Kill 4 Bosses in Liurnia', 'base game'),
		('Kill 5 Bosses in Liurnia', 'base game'),
		('Kill 4 Bosses in Caelid / Dragonbarrow', 'base game'),
		('Kill 5 Bosses in Caelid / Dragonbarrow', 'base game'),
		('Kill 4 Bosses in Altus Plateau / Mt. Gelmir', 'base game'),
		('Kill 5 Bosses in Altus Plateau / Mt. Gelmir', 'base game'),
		('Kill 6 Bosses in Altus Plateau / Mt. Gelmir', 'base game'),
		('Complete 2 Catacombs', 'base game'),
		('Complete 3 Catacombs', 'base game'),
		('Complete 2 Caves or Grottos', 'base game'),
		('Complete 3 Caves or Grottos', 'base game'),
		('Complete 2 Tunnels or Precipices', 'base game'),
		('Complete 3 Tunnels or Precipices', 'base game'),
		('Complete an Altus Plateau or Mt. Gelmir Hero''s Grave', 'base game'),
		('Complete 2 Evergaols', 'base game'),
		('Complete 3 Evergaols', 'base game'),
		('Complete 4 Evergaols', 'base game'),
		('Kill Fire Giant', 'base game'),
		('Acquire Somberstone Bell Bearing [1] and [2]', 'base game'),
		('Acquire Smithing-Stone Bell Bearing [1] and [2]', 'base game'),
		('Acquire Grave and Ghost Glovewort Bell Bearings [1]', 'base game'),
		('Acquire Grave and Ghost Glovewort Bell Bearings [2]', 'base game'),
		('Acquire Margit''s and Mohg''s Shackles', 'base game'),
		('Restore Godrick''s Great Rune', 'base game'),
		('Restore Radahn''s Great Rune', 'base game'),
		('Restore Rykard''s Great Rune', 'base game'),
		('Restore Morgott''s Great Rune', 'base game'),
		('Acquire Sacred Flask +7', 'base game'),
		('Acquire 10 Sacred Flask Charges', 'base game'),
		('Acquire 10 Cracked Pots', 'base game'),
		('Acquire 5 Ritual Pots', 'base game'),
		('Acquire 10 Unique Talismans', 'base game'),
		('Acquire 3 Legendary Talismans', 'base game'),
		('Acquire Both Scarseal Talismans', 'base game'),
		('Take Rya''s hand to Volcano Manor', 'base game'),
		('Return Thops''s Academy Key', 'base game'),
		('Acquire the Fingerslayer Blade', 'base game'),
		('Kill Magnus the Beast Claw', 'base game'),
		('Duplicate a Remembrance', 'base game'),
		('Memory of Grace with 100k+ Runes', 'base game'),
		('Kill 4 NPC Invaders', 'base game'),
		('Kill 3 Friendly NPCs (No Hermit Merchants)', 'base game'),
		('Kill Gurranq', 'base game'),
		('Kill 10 Sheep with AoW Lightning Ram Only', 'base game'),
		('Acquire 12 Unique Sorceries', 'base game'),
		('Acquire 14 Unique Incantations', 'base game'),
		('Rune Level 55', 'base game'),
		('Rune Level 60', 'base game'),
		('Rune Level 65', 'base game'),
		('30 Faith', 'base game'),
		('30 Arcane', 'base game'),

		-- DLC (100+ expanded)
		('30 Intelligence', 'dlc'),
		('Kill Ancient Dragon Lansseax', 'dlc'),
		('Kill Preceptor Miriam', 'dlc'),
		('Give Hyetta 3 Shabriri Grapes', 'dlc'),
		('Give Millicent her Prosthetic Arm', 'dlc'),
		('Kill 3 Unique Tree Spirits', 'dlc'),
		('Acquire 6 Unique Staves', 'dlc'),
		('Acquire 3 Larval Tears from Transforming Enemies', 'dlc'),
		('Acquire 4 Larval Tears from Transforming Enemies', 'dlc'),
		('Acquire 4 Dropped Ashes of War', 'dlc'),
		('Acquire 5 Dropped Ashes of War', 'dlc'),
		('Acquire 6 Dropped Ashes of War', 'dlc'),
		('Acquire 3 Memory Stones', 'dlc'),
		('Acquire 4 Memory Stones', 'dlc'),
		('Acquire 5 Memory Stones', 'dlc'),
		('Acquire 3 Painting Rewards', 'dlc'),
		('Acquire the Full Haligtree Medallion', 'dlc'),
		('Kill Malenia', 'dlc'),
		('Kill Borealis', 'dlc'),
		('Kill Both Astel Bosses', 'dlc'),
		('Kill 4 NPC Bosses', 'dlc'),
		('Kill Misbegotten Crusader', 'dlc'),
		('Acquire the Moon of Nokstella', 'dlc'),
		('Kill Roundtable Knight Vyke', 'dlc'),
		('Kill the Sleeping Golem in Leyndell', 'dlc'),
		('Kill 2 Unique Elder Lions', 'dlc'),
		('Kill 3 Unique Elder Lions', 'dlc'),
		('Kill 4 Unique Elder Lions', 'dlc'),
		('Acquire 2 Imbued Sword Keys', 'dlc'),
		('Acquire 3 Imbued Sword Keys', 'dlc'),
		('Acquire 3 Whetstone Knives', 'dlc'),
		('Acquire 4 Whetstone Knives', 'dlc'),
		('Acquire 3 Unique Seals', 'dlc'),
		('Acquire 4 Unique Seals', 'dlc');

	BEGIN TRANSACTION;

	-- 1. Create a Season
	INSERT INTO season (number) VALUES (1);

	-- 2. Create Sample Matches (Season ID = 1)
	-- Match 1: Parkenharbor vs LilAggy (Winner: LilAggy / Player ID 2)
	INSERT INTO match (player_one_id, player_two_id, winner_id, season_id) 
	VALUES (1, 2, 2, 1);

	-- Match 2: Blanxz vs Ironyeu (Winner: Blanxz / Player ID 3)
	INSERT INTO match (player_one_id, player_two_id, winner_id, season_id) 
	VALUES (3, 4, 3, 1);

	-- Match 3: Greytheerror vs Gustafgabel (Winner: Greytheerror / Player ID 6)
	INSERT INTO match (player_one_id, player_two_id, winner_id, season_id) 
	VALUES (6, 7, 6, 1);


	-- 3. Insert Scores (relative timestamps in seconds <= 7200)
	INSERT INTO score (match_id, player_id, square_id, timestamp) VALUES
	-- Match 1 Progress
	(1, 1, 1, 315),     -- Parkenharbor got Square 1 at 00:05:15 (315s)
	(1, 2, 12, 540),    -- LilAggy got Square 12 at 00:09:00 (540s)
	(1, 1, 45, 1200),   -- Parkenharbor got Square 45 at 00:20:00 (1200s)
	(1, 2, 88, 2450),   -- LilAggy got Square 88 at 00:40:50 (2450s)
	(1, 2, 110, 4100),  -- LilAggy got Square 110 at 01:08:20 (4100s)
	(1, 2, 150, 6800),  -- LilAggy got Square 150 at 01:53:20 (6800s)

	-- Match 2 Progress
	(2, 3, 5, 180),     -- Blanxz got Square 5 at 00:03:00 (180s)
	(2, 4, 9, 420),     -- Ironyeu got Square 9 at 00:07:00 (420s)
	(2, 3, 23, 1890),   -- Blanxz got Square 23 at 00:31:30 (1890s)
	(2, 3, 67, 3600),   -- Blanxz got Square 67 at 01:00:00 (3600s)
	(2, 4, 102, 5340),  -- Ironyeu got Square 102 at 01:29:00 (5340s)
	(2, 3, 133, 7150),  -- Blanxz got Square 133 at 01:59:10 (7150s)

	-- Match 3 Progress
	(3, 6, 14, 600),    -- Greytheerror got Square 14 at 00:10:00 (600s)
	(3, 7, 30, 1420),   -- Gustafgabel got Square 30 at 00:23:40 (1420s)
	(3, 6, 95, 2900),   -- Greytheerror got Square 95 at 00:48:20 (2900s)
	(3, 6, 118, 5100);  -- Greytheerror got Square 118 at 01:25:00 (5100s)

	COMMIT;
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

func (s *Store) GetAllPlayers(ctx context.Context) ([]DBPlayer, error) {
	var players []DBPlayer

	query := "SELECT id, name FROM player"

	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var player DBPlayer
		if err := rows.Scan(&player.ID, &player.Name); err != nil {
			return nil, err
		}
		players = append(players, player)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return players, nil
}

func (s *Store) GetAllSquares(ctx context.Context, limit, offset int) ([]DBSquare, error) {
	var squares []DBSquare

	query := "SELECT id, name, game FROM square ORDER BY id LIMIT ? OFFSET ?"

	rows, err := s.db.QueryContext(ctx, query, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var square DBSquare
		if err := rows.Scan(&square.ID, &square.Name, &square.Game); err != nil {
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

func (s *Store) GetAllSeasons(ctx context.Context) ([]DBSeason, error) {
	var seasons []DBSeason

	query := "SELECT id, number FROM season ORDER BY id"

	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var season DBSeason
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

func (s *Store) CreateMatch(ctx context.Context, seasonID, playerOneID, playerTwoID, winnerID int) error {
	query := "INSERT INTO match (season_id, player_one_id, player_two_id, winner_id) VALUES (?, ?, ?, ?)"

	if _, err := s.db.ExecContext(ctx, query, seasonID, playerOneID, playerTwoID, winnerID); err != nil {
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

func (s *Store) GetMatchesJoined(ctx context.Context, limit, offset int) ([]DBMatchJoin, error) {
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

	var matches []DBMatchJoin
	for rows.Next() {
		var m DBMatchJoin
		err := rows.Scan(
			&m.ID, // Add ID field to DBMatchJoin if needed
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
