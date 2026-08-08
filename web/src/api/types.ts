export interface Page<T> {
	data: T[];
	page: number;
	limit: number;
	total_rows: number;
	total_pages: number;
}

export interface Player {
	id: number;
	name: string;
	twitch_url: string;
	country: string;
}

export interface Season {
	id: number;
	number: number;
}

export interface Square {
	id: number;
	name: string;
	game_type: 'base_game' | 'dlc';
}

export interface MatchPlayerRef {
	id: number;
	name: string;
	points: number;
}

export interface MatchSeasonRef {
	id: number;
	number: number;
}

export interface MatchWinnerRef {
	id: number;
	name: string;
}

export interface Match {
	id: number;
	played_at: string;
	win_condition: 'line' | 'majority';
	game_type: 'base_game' | 'dlc';
	duration: number;
	player_one: MatchPlayerRef;
	player_two: MatchPlayerRef;
	winner: MatchWinnerRef | null;
	season: MatchSeasonRef;
}

export interface NamedRef {
	id: number;
	name: string;
}

export interface Score {
	id: number;
	match_id: number;
	player: NamedRef;
	square: NamedRef;
	timestamp: number;
}

export interface User {
	id: number;
	username: string;
	is_superuser: boolean;
	created_at: string;
}
