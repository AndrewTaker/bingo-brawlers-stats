package service

import (
	"bb/internal/store"
	"context"
	"errors"
	"fmt"
	"math"
	"sort"
	"time"
)

type OverviewStats struct {
	TotalPlayers       int
	TotalSeasons       int
	TotalMatches       int
	TotalScores        int
	TotalDurationSec   int64
	AvgDurationSec     float64
	MatchesByCondition map[string]int
	MatchesByGameType  map[string]int
}

type LeaderboardEntry struct {
	Player            store.Player
	MatchesPlayed     int
	Wins              int
	Losses            int
	Draws             int
	WinRate           float64
	TotalPoints       int
	AvgPointsPerMatch float64
	CurrentWinStreak  int
	BestWinStreak     int
}

type PlayerOverall struct {
	MatchesPlayed     int
	Wins              int
	Losses            int
	Draws             int
	WinRate           float64
	TotalPoints       int
	AvgPointsPerMatch float64
	CurrentWinStreak  int
	BestWinStreak     int
}

type SeasonBreakdown struct {
	Season        store.Season
	MatchesPlayed int
	Wins          int
	Losses        int
	Draws         int
	WinRate       float64
	Points        int
}

type ConditionBreakdown struct {
	Condition     string
	MatchesPlayed int
	Wins          int
	Losses        int
}

type GameTypeBreakdown struct {
	GameType      string
	MatchesPlayed int
	Wins          int
	Losses        int
}

type OpponentBreakdown struct {
	Opponent      store.Player
	Meetings      int
	Wins          int
	Losses        int
	Draws         int
	PointsFor     int
	PointsAgainst int
}

type SquareCount struct {
	Square store.Square
	Count  int
}

type RecentMatch struct {
	MatchID       int64
	Opponent      store.Player
	Result        string // W, L, D
	PointsFor     int
	PointsAgainst int
	SeasonNumber  int64
	PlayedAt      time.Time
	WinCondition  string
}

type PlayerStats struct {
	Player         store.Player
	Overall        PlayerOverall
	BySeason       []SeasonBreakdown
	ByCondition    []ConditionBreakdown
	ByGameType     []GameTypeBreakdown
	VsOpponents    []OpponentBreakdown
	TopSquares     []SquareCount
	FavoriteSquare *SquareCount
	Recent         []RecentMatch
}

type FavoriteSquare struct {
	Player *store.Player
	Season *store.Season
	Square *SquareCount
}

type H2HTotal struct {
	Meetings        int
	PlayerOneWins   int
	PlayerTwoWins   int
	Draws           int
	PlayerOnePoints int
	PlayerTwoPoints int
	AvgDurationSec  float64
}

type H2HSeason struct {
	Season          store.Season
	Meetings        int
	PlayerOneWins   int
	PlayerTwoWins   int
	Draws           int
	PlayerOnePoints int
	PlayerTwoPoints int
}

type HeadToHead struct {
	PlayerOne store.Player
	PlayerTwo store.Player
	Overall   H2HTotal
	BySeason  []H2HSeason
}

type ChampionRef struct {
	ID   int64
	Name string
	Wins int
}

type SeasonPlayerEntry struct {
	Player        store.Player
	MatchesPlayed int
	Wins          int
	Losses        int
	Draws         int
	WinRate       float64
	Points        int
}

type SeasonStats struct {
	Season       store.Season
	TotalMatches int
	TotalScores  int
	PlayersCount int
	Champion     *ChampionRef
	RunnerUp     *ChampionRef
	TopPlayers   []SeasonPlayerEntry
}

type SquareEarliest struct {
	Square          store.Square
	Count           int
	AvgTimestampSec float64
	FirstCount      int
}

type SquareStats struct {
	TotalSquares     int
	TotalCompletions int
	MostCompleted    []SquareCount
	Earliest         []SquareEarliest
	LeastCompleted   []SquareCount
}

type statsData struct {
	matches []store.MatchStats
	scores  []store.ScoreStats
	players map[int64]store.Player
	seasons map[int64]store.Season
	squares map[int64]store.Square
}

func (s *Service) loadStats(ctx context.Context) (*statsData, error) {
	matches, err := s.store.AllMatches(ctx)
	if err != nil {
		return nil, fmt.Errorf("service.loadStats matches: %w", err)
	}

	scores, err := s.store.AllScores(ctx)
	if err != nil {
		return nil, fmt.Errorf("service.loadStats scores: %w", err)
	}

	playersList, err := s.store.AllPlayers(ctx)
	if err != nil {
		return nil, fmt.Errorf("service.loadStats players: %w", err)
	}

	seasonsList, err := s.store.AllSeasons(ctx)
	if err != nil {
		return nil, fmt.Errorf("service.loadStats seasons: %w", err)
	}

	squaresList, err := s.store.AllSquares(ctx)
	if err != nil {
		return nil, fmt.Errorf("service.loadStats squares: %w", err)
	}

	players := make(map[int64]store.Player, len(playersList))
	for _, p := range playersList {
		players[p.ID] = p
	}

	seasons := make(map[int64]store.Season, len(seasonsList))
	for _, se := range seasonsList {
		seasons[se.ID] = se
	}

	squares := make(map[int64]store.Square, len(squaresList))
	for _, sq := range squaresList {
		squares[sq.ID] = sq
	}

	return &statsData{matches: matches, scores: scores, players: players, seasons: seasons, squares: squares}, nil
}

func groupScores(scores []store.ScoreStats) map[int64][]store.ScoreStats {
	grouped := make(map[int64][]store.ScoreStats)
	for _, sc := range scores {
		grouped[sc.MatchID] = append(grouped[sc.MatchID], sc)
	}
	return grouped
}

func matchGameType(matchID int64, scoresByMatch map[int64][]store.ScoreStats) string {
	types := make(map[string]bool)
	for _, sc := range scoresByMatch[matchID] {
		types[sc.GameType] = true
	}

	switch len(types) {
	case 0:
		return "unknown"
	case 1:
		for t := range types {
			return t
		}
	}
	return "mixed"
}

// playerResultInMatch reports whether a player participated in a match, whether
// they won it, and how many points they scored.
func playerResultInMatch(m store.MatchStats, playerID int64) (participated, won bool, points int) {
	switch playerID {
	case m.PlayerOneID:
		return true, m.WinnerID != nil && *m.WinnerID == playerID, m.PlayerOnePoints
	case m.PlayerTwoID:
		return true, m.WinnerID != nil && *m.WinnerID == playerID, m.PlayerTwoPoints
	default:
		return false, false, 0
	}
}

func round4(v float64) float64 {
	return math.Round(v*10000) / 10000
}

func winRate(wins, matchesPlayed int) float64 {
	if matchesPlayed == 0 {
		return 0
	}
	return round4(float64(wins) / float64(matchesPlayed))
}

// streaks computes current and best consecutive win streaks over matches that
// are already ordered chronologically.
func streaks(matches []store.MatchStats, playerID int64) (current, best int) {
	cur := 0
	for _, m := range matches {
		participated, won, _ := playerResultInMatch(m, playerID)
		if !participated {
			continue
		}
		if won {
			cur++
			if cur > best {
				best = cur
			}
		} else {
			cur = 0
		}
	}
	return cur, best
}

func (s *Service) GetOverview(ctx context.Context) (OverviewStats, error) {
	data, err := s.loadStats(ctx)
	if err != nil {
		return OverviewStats{}, err
	}

	scoresByMatch := groupScores(data.scores)

	var totalDuration int64
	byCondition := make(map[string]int)
	byGameType := make(map[string]int)

	for _, m := range data.matches {
		totalDuration += int64(m.Duration)
		byCondition[m.WinCondition]++
		byGameType[matchGameType(m.ID, scoresByMatch)]++
	}

	avgDuration := 0.0
	if len(data.matches) > 0 {
		avgDuration = round4(float64(totalDuration) / float64(len(data.matches)))
	}

	return OverviewStats{
		TotalPlayers:       len(data.players),
		TotalSeasons:       len(data.seasons),
		TotalMatches:       len(data.matches),
		TotalScores:        len(data.scores),
		TotalDurationSec:   totalDuration,
		AvgDurationSec:     avgDuration,
		MatchesByCondition: byCondition,
		MatchesByGameType:  byGameType,
	}, nil
}

func (s *Service) GetLeaderboard(ctx context.Context, seasonID *int64, sortBy string) ([]LeaderboardEntry, error) {
	data, err := s.loadStats(ctx)
	if err != nil {
		return nil, err
	}

	matches := data.matches
	if seasonID != nil {
		if _, ok := data.seasons[*seasonID]; !ok {
			return nil, store.ErrNotFound
		}
		filtered := make([]store.MatchStats, 0, len(matches))
		for _, m := range matches {
			if m.SeasonID == *seasonID {
				filtered = append(filtered, m)
			}
		}
		matches = filtered
	}

	entries := make([]LeaderboardEntry, 0, len(data.players))
	for _, p := range data.players {
		entry := LeaderboardEntry{Player: p}

		for _, m := range matches {
			participated, won, points := playerResultInMatch(m, p.ID)
			if !participated {
				continue
			}
			entry.MatchesPlayed++
			switch {
			case won:
				entry.Wins++
			case m.WinnerID == nil:
				entry.Draws++
			default:
				entry.Losses++
			}
			entry.TotalPoints += points
		}

		entry.WinRate = winRate(entry.Wins, entry.MatchesPlayed)
		if entry.MatchesPlayed > 0 {
			entry.AvgPointsPerMatch = round4(float64(entry.TotalPoints) / float64(entry.MatchesPlayed))
		}
		entry.CurrentWinStreak, entry.BestWinStreak = streaks(matches, p.ID)

		entries = append(entries, entry)
	}

	sortLeaderboard(entries, sortBy)

	return entries, nil
}

func sortLeaderboard(entries []LeaderboardEntry, sortBy string) {
	less := func(a, b LeaderboardEntry) bool {
		if a.Wins != b.Wins {
			return a.Wins > b.Wins
		}
		if a.WinRate != b.WinRate {
			return a.WinRate > b.WinRate
		}
		if a.TotalPoints != b.TotalPoints {
			return a.TotalPoints > b.TotalPoints
		}
		return a.Player.Name < b.Player.Name
	}

	switch sortBy {
	case "win_rate":
		less = func(a, b LeaderboardEntry) bool {
			if a.WinRate != b.WinRate {
				return a.WinRate > b.WinRate
			}
			return a.Player.Name < b.Player.Name
		}
	case "points":
		less = func(a, b LeaderboardEntry) bool {
			if a.TotalPoints != b.TotalPoints {
				return a.TotalPoints > b.TotalPoints
			}
			return a.Player.Name < b.Player.Name
		}
	case "matches":
		less = func(a, b LeaderboardEntry) bool {
			if a.MatchesPlayed != b.MatchesPlayed {
				return a.MatchesPlayed > b.MatchesPlayed
			}
			return a.Player.Name < b.Player.Name
		}
	}

	sort.SliceStable(entries, func(i, j int) bool {
		return less(entries[i], entries[j])
	})
}

func (s *Service) GetPlayerStats(ctx context.Context, playerID int64, seasonID *int64) (*PlayerStats, error) {
	data, err := s.loadStats(ctx)
	if err != nil {
		return nil, err
	}

	player, ok := data.players[playerID]
	if !ok {
		return nil, store.ErrNotFound
	}
	if seasonID != nil {
		if _, ok := data.seasons[*seasonID]; !ok {
			return nil, store.ErrNotFound
		}
	}

	matches := data.matches
	if seasonID != nil {
		filtered := make([]store.MatchStats, 0, len(matches))
		for _, m := range matches {
			if m.SeasonID == *seasonID {
				filtered = append(filtered, m)
			}
		}
		matches = filtered
	}

	scoresByMatch := groupScores(data.scores)

	result := &PlayerStats{Player: player}
	overall := &result.Overall

	seasonAgg := make(map[int64]*SeasonBreakdown)
	conditionAgg := make(map[string]*ConditionBreakdown)
	gameTypeAgg := make(map[string]*GameTypeBreakdown)
	opponentAgg := make(map[int64]*OpponentBreakdown)
	recent := make([]RecentMatch, 0)

	for _, m := range matches {
		participated, won, points := playerResultInMatch(m, playerID)
		if !participated {
			continue
		}

		overall.MatchesPlayed++
		switch {
		case won:
			overall.Wins++
		case m.WinnerID == nil:
			overall.Draws++
		default:
			overall.Losses++
		}
		overall.TotalPoints += points

		// season breakdown
		sb, ok := seasonAgg[m.SeasonID]
		if !ok {
			se := data.seasons[m.SeasonID]
			sb = &SeasonBreakdown{Season: se}
			seasonAgg[m.SeasonID] = sb
		}
		sb.MatchesPlayed++
		if won {
			sb.Wins++
		} else if m.WinnerID == nil {
			sb.Draws++
		} else {
			sb.Losses++
		}
		sb.Points += points

		// condition breakdown
		cb, ok := conditionAgg[m.WinCondition]
		if !ok {
			cb = &ConditionBreakdown{Condition: m.WinCondition}
			conditionAgg[m.WinCondition] = cb
		}
		cb.MatchesPlayed++
		if won {
			cb.Wins++
		} else if m.WinnerID != nil {
			cb.Losses++
		}

		// game type breakdown
		gt := matchGameType(m.ID, scoresByMatch)
		gb, ok := gameTypeAgg[gt]
		if !ok {
			gb = &GameTypeBreakdown{GameType: gt}
			gameTypeAgg[gt] = gb
		}
		gb.MatchesPlayed++
		if won {
			gb.Wins++
		} else if m.WinnerID != nil {
			gb.Losses++
		}

		// head-to-head vs opponent
		opponentID := m.PlayerTwoID
		if m.PlayerOneID == playerID {
			opponentID = m.PlayerTwoID
		} else {
			opponentID = m.PlayerOneID
		}
		ob, ok := opponentAgg[opponentID]
		if !ok {
			ob = &OpponentBreakdown{Opponent: data.players[opponentID]}
			opponentAgg[opponentID] = ob
		}
		ob.Meetings++
		if won {
			ob.Wins++
		} else if m.WinnerID == nil {
			ob.Draws++
		} else {
			ob.Losses++
		}
		ob.PointsFor += points
		ob.PointsAgainst += playerResultPoints(m, opponentID)

		// recent form
		recent = append(recent, RecentMatch{
			MatchID:       m.ID,
			Opponent:      data.players[opponentID],
			Result:        recentResult(m, playerID),
			PointsFor:     points,
			PointsAgainst: playerResultPoints(m, opponentID),
			SeasonNumber:  m.SeasonNumber,
			PlayedAt:      m.PlayedAt,
			WinCondition:  m.WinCondition,
		})
	}

	overall.WinRate = winRate(overall.Wins, overall.MatchesPlayed)
	if overall.MatchesPlayed > 0 {
		overall.AvgPointsPerMatch = round4(float64(overall.TotalPoints) / float64(overall.MatchesPlayed))
	}
	overall.CurrentWinStreak, overall.BestWinStreak = streaks(matches, playerID)

	// by season
	result.BySeason = make([]SeasonBreakdown, 0, len(seasonAgg))
	for _, sb := range seasonAgg {
		sb.WinRate = winRate(sb.Wins, sb.MatchesPlayed)
		result.BySeason = append(result.BySeason, *sb)
	}
	sort.Slice(result.BySeason, func(i, j int) bool {
		return result.BySeason[i].Season.Number < result.BySeason[j].Season.Number
	})

	// by condition
	result.ByCondition = make([]ConditionBreakdown, 0, len(conditionAgg))
	for _, cb := range conditionAgg {
		result.ByCondition = append(result.ByCondition, *cb)
	}
	sort.Slice(result.ByCondition, func(i, j int) bool {
		return result.ByCondition[i].Condition < result.ByCondition[j].Condition
	})

	// by game type
	result.ByGameType = make([]GameTypeBreakdown, 0, len(gameTypeAgg))
	for _, gb := range gameTypeAgg {
		result.ByGameType = append(result.ByGameType, *gb)
	}
	sort.Slice(result.ByGameType, func(i, j int) bool {
		return result.ByGameType[i].GameType < result.ByGameType[j].GameType
	})

	// vs opponents
	result.VsOpponents = make([]OpponentBreakdown, 0, len(opponentAgg))
	for _, ob := range opponentAgg {
		result.VsOpponents = append(result.VsOpponents, *ob)
	}
	sort.Slice(result.VsOpponents, func(i, j int) bool {
		if result.VsOpponents[i].Meetings != result.VsOpponents[j].Meetings {
			return result.VsOpponents[i].Meetings > result.VsOpponents[j].Meetings
		}
		return result.VsOpponents[i].Opponent.Name < result.VsOpponents[j].Opponent.Name
	})

	// top squares
	matchSeason := make(map[int64]int64, len(data.matches))
	for _, m := range data.matches {
		matchSeason[m.ID] = m.SeasonID
	}
	result.TopSquares = topSquareCounts(data.scores, matchSeason, &playerID, seasonID)
	if len(result.TopSquares) > 10 {
		result.TopSquares = result.TopSquares[:10]
	}
	if len(result.TopSquares) > 0 {
		favorite := result.TopSquares[0]
		result.FavoriteSquare = &favorite
	}

	// recent form, most recent first
	sort.Slice(recent, func(i, j int) bool {
		return recent[i].PlayedAt.After(recent[j].PlayedAt)
	})
	if len(recent) > 10 {
		recent = recent[:10]
	}
	result.Recent = recent

	return result, nil
}

func playerResultPoints(m store.MatchStats, playerID int64) int {
	switch playerID {
	case m.PlayerOneID:
		return m.PlayerOnePoints
	case m.PlayerTwoID:
		return m.PlayerTwoPoints
	default:
		return 0
	}
}

func recentResult(m store.MatchStats, playerID int64) string {
	if m.WinnerID == nil {
		return "D"
	}
	if *m.WinnerID == playerID {
		return "W"
	}
	return "L"
}

// topSquareCounts aggregates square completion counts, optionally restricted to
// a single player and/or a single season, sorted by count descending then name
// ascending. A nil playerID counts squares across all players.
func topSquareCounts(scores []store.ScoreStats, matchSeason map[int64]int64, playerID, seasonID *int64) []SquareCount {
	counts := make(map[int64]*SquareCount)
	for _, sc := range scores {
		if playerID != nil && sc.PlayerID != *playerID {
			continue
		}
		if seasonID != nil && matchSeason[sc.MatchID] != *seasonID {
			continue
		}
		entry, ok := counts[sc.SquareID]
		if !ok {
			entry = &SquareCount{Square: store.Square{ID: sc.SquareID, Name: sc.SquareName, GameType: sc.GameType}}
			counts[sc.SquareID] = entry
		}
		entry.Count++
	}

	result := make([]SquareCount, 0, len(counts))
	for _, entry := range counts {
		result = append(result, *entry)
	}
	sort.Slice(result, func(i, j int) bool {
		if result[i].Count != result[j].Count {
			return result[i].Count > result[j].Count
		}
		return result[i].Square.Name < result[j].Square.Name
	})
	return result
}

// GetFavoriteSquare returns the most-completed square for an optional player
// within an optional season. When no player is given, the most popular square
// within the season (across all players) is returned.
func (s *Service) GetFavoriteSquare(ctx context.Context, playerID, seasonID *int64) (*FavoriteSquare, error) {
	data, err := s.loadStats(ctx)
	if err != nil {
		return nil, err
	}

	if playerID != nil {
		if _, ok := data.players[*playerID]; !ok {
			return nil, store.ErrNotFound
		}
	}
	if seasonID != nil {
		if _, ok := data.seasons[*seasonID]; !ok {
			return nil, store.ErrNotFound
		}
	}

	matchSeason := make(map[int64]int64, len(data.matches))
	for _, m := range data.matches {
		matchSeason[m.ID] = m.SeasonID
	}

	counts := topSquareCounts(data.scores, matchSeason, playerID, seasonID)
	if len(counts) == 0 {
		return nil, store.ErrNotFound
	}

	result := &FavoriteSquare{Square: &counts[0]}
	if playerID != nil {
		p := data.players[*playerID]
		result.Player = &p
	}
	if seasonID != nil {
		se := data.seasons[*seasonID]
		result.Season = &se
	}
	return result, nil
}

func (s *Service) GetHeadToHead(ctx context.Context, playerOneID, playerTwoID int64) (*HeadToHead, error) {
	if playerOneID == playerTwoID {
		return nil, errors.New("players must be different")
	}

	data, err := s.loadStats(ctx)
	if err != nil {
		return nil, err
	}

	playerOne, ok := data.players[playerOneID]
	if !ok {
		return nil, store.ErrNotFound
	}
	playerTwo, ok := data.players[playerTwoID]
	if !ok {
		return nil, store.ErrNotFound
	}

	result := &HeadToHead{PlayerOne: playerOne, PlayerTwo: playerTwo}
	overall := &result.Overall
	seasonAgg := make(map[int64]*H2HSeason)

	for _, m := range data.matches {
		switch {
		case m.PlayerOneID == playerOneID && m.PlayerTwoID == playerTwoID:
		case m.PlayerOneID == playerTwoID && m.PlayerTwoID == playerOneID:
		default:
			continue
		}

		overall.Meetings++
		overall.AvgDurationSec += float64(m.Duration)

		switch {
		case m.WinnerID == nil:
			overall.Draws++
		case *m.WinnerID == playerOneID:
			overall.PlayerOneWins++
		default:
			overall.PlayerTwoWins++
		}

		onePoints := playerResultPoints(m, playerOneID)
		twoPoints := playerResultPoints(m, playerTwoID)
		overall.PlayerOnePoints += onePoints
		overall.PlayerTwoPoints += twoPoints

		agg, ok := seasonAgg[m.SeasonID]
		if !ok {
			agg = &H2HSeason{Season: data.seasons[m.SeasonID]}
			seasonAgg[m.SeasonID] = agg
		}
		agg.Meetings++
		switch {
		case m.WinnerID == nil:
			agg.Draws++
		case *m.WinnerID == playerOneID:
			agg.PlayerOneWins++
		default:
			agg.PlayerTwoWins++
		}
		agg.PlayerOnePoints += onePoints
		agg.PlayerTwoPoints += twoPoints
	}

	if overall.Meetings > 0 {
		overall.AvgDurationSec = round4(overall.AvgDurationSec / float64(overall.Meetings))
	}

	result.BySeason = make([]H2HSeason, 0, len(seasonAgg))
	for _, agg := range seasonAgg {
		result.BySeason = append(result.BySeason, *agg)
	}
	sort.Slice(result.BySeason, func(i, j int) bool {
		return result.BySeason[i].Season.Number < result.BySeason[j].Season.Number
	})

	return result, nil
}

func (s *Service) GetSeasons(ctx context.Context) ([]SeasonStats, error) {
	data, err := s.loadStats(ctx)
	if err != nil {
		return nil, err
	}

	scoresByMatch := groupScores(data.scores)

	result := make([]SeasonStats, 0, len(data.seasons))
	for _, se := range data.seasons {
		ss := SeasonStats{Season: se}

		playerAgg := make(map[int64]*SeasonPlayerEntry)
		for _, m := range data.matches {
			if m.SeasonID != se.ID {
				continue
			}
			ss.TotalMatches++
			ss.TotalScores += len(scoresByMatch[m.ID])

			for _, pid := range []int64{m.PlayerOneID, m.PlayerTwoID} {
				entry, ok := playerAgg[pid]
				if !ok {
					entry = &SeasonPlayerEntry{Player: data.players[pid]}
					playerAgg[pid] = entry
				}
				participated, won, points := playerResultInMatch(m, pid)
				if !participated {
					continue
				}
				entry.MatchesPlayed++
				switch {
				case won:
					entry.Wins++
				case m.WinnerID == nil:
					entry.Draws++
				default:
					entry.Losses++
				}
				entry.Points += points
			}
		}
		ss.PlayersCount = len(playerAgg)

		entries := make([]SeasonPlayerEntry, 0, len(playerAgg))
		for _, entry := range playerAgg {
			entry.WinRate = winRate(entry.Wins, entry.MatchesPlayed)
			entries = append(entries, *entry)
		}
		sort.Slice(entries, func(i, j int) bool {
			if entries[i].Wins != entries[j].Wins {
				return entries[i].Wins > entries[j].Wins
			}
			if entries[i].WinRate != entries[j].WinRate {
				return entries[i].WinRate > entries[j].WinRate
			}
			if entries[i].Points != entries[j].Points {
				return entries[i].Points > entries[j].Points
			}
			return entries[i].Player.Name < entries[j].Player.Name
		})

		if len(entries) > 0 {
			ss.Champion = &ChampionRef{
				ID:   entries[0].Player.ID,
				Name: entries[0].Player.Name,
				Wins: entries[0].Wins,
			}
		}
		if len(entries) > 1 {
			ss.RunnerUp = &ChampionRef{
				ID:   entries[1].Player.ID,
				Name: entries[1].Player.Name,
				Wins: entries[1].Wins,
			}
		}
		if len(entries) > 3 {
			entries = entries[:3]
		}
		ss.TopPlayers = entries

		result = append(result, ss)
	}

	sort.Slice(result, func(i, j int) bool {
		return result[i].Season.Number < result[j].Season.Number
	})

	return result, nil
}

// GetSquareStats aggregates squares across all scores: overall completion
// counts, the squares completed earliest within matches (using score
// timestamps relative to match start), and the least-completed squares.
func (s *Service) GetSquareStats(ctx context.Context) (*SquareStats, error) {
	data, err := s.loadStats(ctx)
	if err != nil {
		return nil, err
	}

	type squareAgg struct {
		square   store.Square
		count    int
		sumTS    int64
		firstCnt int
	}
	agg := make(map[int64]*squareAgg)
	firstByMatch := make(map[int64]int)

	// first pass: count completions, accumulate timestamps, and find the
	// earliest timestamp within each match
	for _, sc := range data.scores {
		a, ok := agg[sc.SquareID]
		if !ok {
			a = &squareAgg{square: store.Square{ID: sc.SquareID, Name: sc.SquareName, GameType: sc.GameType}}
			agg[sc.SquareID] = a
		}
		a.count++
		a.sumTS += int64(sc.Timestamp)
		if t, ok := firstByMatch[sc.MatchID]; !ok || sc.Timestamp < t {
			firstByMatch[sc.MatchID] = sc.Timestamp
		}
	}

	// second pass: count how often each square was completed first in a match
	for _, sc := range data.scores {
		if firstByMatch[sc.MatchID] == sc.Timestamp {
			agg[sc.SquareID].firstCnt++
		}
	}

	most := make([]SquareCount, 0, len(agg))
	earliest := make([]SquareEarliest, 0, len(agg))
	for _, a := range agg {
		most = append(most, SquareCount{Square: a.square, Count: a.count})
		avg := 0.0
		if a.count > 0 {
			avg = round4(float64(a.sumTS) / float64(a.count))
		}
		earliest = append(earliest, SquareEarliest{
			Square:          a.square,
			Count:           a.count,
			AvgTimestampSec: avg,
			FirstCount:      a.firstCnt,
		})
	}

	sort.Slice(most, func(i, j int) bool {
		if most[i].Count != most[j].Count {
			return most[i].Count > most[j].Count
		}
		return most[i].Square.Name < most[j].Square.Name
	})
	if len(most) > 10 {
		most = most[:10]
	}

	sort.Slice(earliest, func(i, j int) bool {
		if earliest[i].AvgTimestampSec != earliest[j].AvgTimestampSec {
			return earliest[i].AvgTimestampSec < earliest[j].AvgTimestampSec
		}
		if earliest[i].FirstCount != earliest[j].FirstCount {
			return earliest[i].FirstCount > earliest[j].FirstCount
		}
		return earliest[i].Square.Name < earliest[j].Square.Name
	})
	if len(earliest) > 10 {
		earliest = earliest[:10]
	}

	// least completed: include squares with zero completions
	least := make([]SquareCount, 0, len(data.squares))
	for _, sq := range data.squares {
		count := 0
		if a, ok := agg[sq.ID]; ok {
			count = a.count
		}
		least = append(least, SquareCount{Square: sq, Count: count})
	}
	sort.Slice(least, func(i, j int) bool {
		if least[i].Count != least[j].Count {
			return least[i].Count < least[j].Count
		}
		return least[i].Square.Name < least[j].Square.Name
	})
	if len(least) > 10 {
		least = least[:10]
	}

	return &SquareStats{
		TotalSquares:     len(data.squares),
		TotalCompletions: len(data.scores),
		MostCompleted:    most,
		Earliest:         earliest,
		LeastCompleted:   least,
	}, nil
}
