package store

import "context"

type Season struct {
	ID     int
	Number string
}

func (s *Store) GetAllSeasons(ctx context.Context) ([]Season, error) {
	var seasons []Season

	query := "SELECT id, number FROM season ORDER BY id"

	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var season Season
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
