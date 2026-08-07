import { request } from './client';
import type { Player } from './types';

export interface PlayerRef {
	id: number;
	name: string;
	twitch_url: string;
	country: string;
}

export interface SeasonRef {
	id: number;
	number: number;
}

export interface SquareRef {
	id: number;
	name: string;
	game_type: string;
}

export interface Overview {
	total_players: number;
	total_seasons: number;
	total_matches: number;
	total_scores: number;
	total_duration_sec: number;
	avg_duration_sec: number;
	matches_by_condition: Record<string, number>;
	matches_by_game_type: Record<string, number>;
}

export interface LeaderboardEntry {
	player: Player;
	matches_played: number;
	wins: number;
	losses: number;
	draws: number;
	win_rate: number;
	total_points: number;
	avg_points_per_match: number;
	current_win_streak: number;
	best_win_streak: number;
}

export interface Leaderboard {
	season_id: number | null;
	sort: string;
	data: LeaderboardEntry[];
}

export interface SeasonBreakdown {
	season: SeasonRef;
	matches_played: number;
	wins: number;
	losses: number;
	draws: number;
	win_rate: number;
	points: number;
}

export interface ConditionBreakdown {
	condition: string;
	matches_played: number;
	wins: number;
	losses: number;
}

export interface GameTypeBreakdown {
	game_type: string;
	matches_played: number;
	wins: number;
	losses: number;
}

export interface OpponentBreakdown {
	opponent: Player;
	meetings: number;
	wins: number;
	losses: number;
	draws: number;
	points_for: number;
	points_against: number;
}

export interface SquareCount {
	square: SquareRef;
	count: number;
}

export interface RecentMatch {
	match_id: number;
	opponent: Player;
	result: 'W' | 'L' | 'D';
	points_for: number;
	points_against: number;
	season_number: number;
	played_at: string;
	win_condition: string;
}

export interface PlayerOverall {
	matches_played: number;
	wins: number;
	losses: number;
	draws: number;
	win_rate: number;
	total_points: number;
	avg_points_per_match: number;
	current_win_streak: number;
	best_win_streak: number;
}

export interface PlayerStats {
	player: Player;
	overall: PlayerOverall;
	by_season: SeasonBreakdown[];
	by_condition: ConditionBreakdown[];
	by_game_type: GameTypeBreakdown[];
	vs_opponents: OpponentBreakdown[];
	top_squares: SquareCount[];
	favorite_square: SquareCount | null;
	recent: RecentMatch[];
}

export interface FavoriteSquare {
	player: Player | null;
	season: SeasonRef | null;
	square: SquareRef;
	count: number;
}

export interface H2HOverall {
	meetings: number;
	player_one_wins: number;
	player_two_wins: number;
	draws: number;
	player_one_points: number;
	player_two_points: number;
	avg_duration_sec: number;
}

export interface H2HSeason {
	season: SeasonRef;
	meetings: number;
	player_one_wins: number;
	player_two_wins: number;
	draws: number;
	player_one_points: number;
	player_two_points: number;
}

export interface HeadToHead {
	player_one: Player;
	player_two: Player;
	overall: H2HOverall;
	by_season: H2HSeason[];
}

export interface ChampionRef {
	id: number;
	name: string;
	wins: number;
}

export interface SeasonPlayerEntry {
	player: Player;
	matches_played: number;
	wins: number;
	losses: number;
	draws: number;
	win_rate: number;
	points: number;
}

export interface SeasonStats {
	season: SeasonRef;
	total_matches: number;
	total_scores: number;
	players_count: number;
	champion: ChampionRef | null;
	runner_up: ChampionRef | null;
	top_players: SeasonPlayerEntry[];
}

export interface SeasonsResponse {
	data: SeasonStats[];
}

export interface SquareEarliest {
	square: SquareRef;
	count: number;
	avg_timestamp_sec: number;
	first_count: number;
}

export interface SquareStats {
	total_squares: number;
	total_completions: number;
	most_completed: SquareCount[];
	earliest: SquareEarliest[];
	least_completed: SquareCount[];
}

export interface LeaderboardParams {
	seasonId?: number;
	sort?: 'wins' | 'win_rate' | 'points' | 'matches';
}

export const statsApi = {
	getOverview: (): Promise<Overview> => request<Overview>('/api/v1/stats/overview'),

	getLeaderboard: (params: LeaderboardParams = {}): Promise<Leaderboard> => {
		const qs = new URLSearchParams();
		if (params.seasonId) qs.set('season_id', String(params.seasonId));
		if (params.sort) qs.set('sort', params.sort);
		const url = qs.size ? `/api/v1/stats/leaderboard?${qs.toString()}` : '/api/v1/stats/leaderboard';
		return request<Leaderboard>(url);
	},

	getPlayerStats: (id: number, seasonId?: number): Promise<PlayerStats> => {
		const qs = new URLSearchParams();
		if (seasonId) qs.set('season_id', String(seasonId));
		const url = qs.size ? `/api/v1/stats/players/${id}?${qs.toString()}` : `/api/v1/stats/players/${id}`;
		return request<PlayerStats>(url);
	},

	getHeadToHead: (playerOneId: number, playerTwoId: number): Promise<HeadToHead> =>
		request<HeadToHead>(
			`/api/v1/stats/head2head?player_one_id=${playerOneId}&player_two_id=${playerTwoId}`,
		),

	getFavoriteSquare: (params: { playerId?: number; seasonId?: number } = {}): Promise<FavoriteSquare> => {
		const qs = new URLSearchParams();
		if (params.playerId) qs.set('player_id', String(params.playerId));
		if (params.seasonId) qs.set('season_id', String(params.seasonId));
		const url = qs.size ? `/api/v1/stats/favorite-square?${qs.toString()}` : '/api/v1/stats/favorite-square';
		return request<FavoriteSquare>(url);
	},

	getSeasons: (): Promise<SeasonsResponse> => request<SeasonsResponse>('/api/v1/stats/seasons'),

	getSquareStats: (): Promise<SquareStats> => request<SquareStats>('/api/v1/stats/squares'),
};
