package store

// type Match struct {
// 	ID              int
// 	PlayerOneID     int
// 	PlayerOnePoints int
// 	PlayerTwoID     int
// 	PlayerTwoPoints int
// 	WinnerID        int
// 	SeasonID        int
// 	PlayedAt        time.Time
// 	WinCondition    string
// 	Duration        int
// }
//
// func (s *Store) GetAllMatches(ctx context.Context, limit, offset int) ([]dbMatchJoin, error) {
// 	query := `
// 	SELECT
// 		m.id,
// 		p1.id, p1.name,
// 		p2.id, p2.name,
// 		COALESCE(w.id, 0), COALESCE(w.name, ''),
// 		s.id, CAST(s.number AS TEXT)
// 	FROM match m
// 	JOIN player p1 ON m.player_one_id = p1.id
// 	JOIN player p2 ON m.player_two_id = p2.id
// 	LEFT JOIN player w ON m.winner_id = w.id
// 	JOIN season s ON m.season_id = s.id
// 	ORDER BY m.id DESC
// 	LIMIT ? OFFSET ?
// 	`
//
// 	rows, err := s.db.QueryContext(ctx, query, limit, offset)
// 	if err != nil {
// 		return nil, fmt.Errorf("query matches: %w", err)
// 	}
// 	defer rows.Close()
//
// 	var matches []dbMatchJoin
// 	for rows.Next() {
// 		var m dbMatchJoin
// 		err := rows.Scan(
// 			&m.ID,
// 			&m.PlayerOne.ID, &m.PlayerOne.Name,
// 			&m.PlayerTwo.ID, &m.PlayerTwo.Name,
// 			&m.Winner.ID, &m.Winner.Name,
// 			&m.Season.ID, &m.Season.Number,
// 		)
// 		if err != nil {
// 			return nil, fmt.Errorf("scan match row: %w", err)
// 		}
// 		matches = append(matches, m)
// 	}
//
// 	if err := rows.Err(); err != nil {
// 		return nil, err
// 	}
//
// 	return matches, nil
// }
//
// func (s *Store) CreateMatch(ctx context.Context, p CreateMatchParams) error {
// 	query := `
// 	INSERT INTO match (player_one_id, player_one_points, player_two_id, player_two_points, winner_id, season_id, played_at, win_condition, duration)
// 	VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
// 	`
//
// 	if _, err := s.db.ExecContext(
// 		ctx,
// 		query,
// 		p.PlayerOneID,
// 		p.PlayerOnePoints,
// 		p.PlayerTwoID,
// 		p.PlayerTwoPoints,
// 		p.WinnerID,
// 		p.SeasonID,
// 		p.PlayedAt,
// 		p.WinCondition,
// 		p.Duration,
// 	); err != nil {
// 		return err
// 	}
//
// 	return nil
// }
//
// func (s *Store) CountMatches(ctx context.Context) (int, error) {
// 	var count int
//
// 	if err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM match").Scan(&count); err != nil {
// 		return 0, err
// 	}
//
// 	return count, nil
// }
