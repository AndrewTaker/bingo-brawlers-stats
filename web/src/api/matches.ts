import { list, listAll, request } from './client';
import type { Match, Page } from './types';

export interface CreateMatchPayload {
	player_one_id: number;
	player_two_id: number;
	winner_id?: number | null;
	season_id: number;
	played_at?: string | null;
	win_condition: 'line' | 'majority';
	game_type: 'base_game' | 'dlc';
	duration: number;
}

export interface UpdateMatchPayload {
	player_one_id?: number;
	player_two_id?: number;
	winner_id?: number | null;
	season_id?: number;
	played_at?: string | null;
	win_condition?: 'line' | 'majority';
	game_type?: 'base_game' | 'dlc';
	duration?: number;
}

const BASE_URL = '/api/v1/matches';

export const matchesApi = {
	getAll: (page = 1, limit = 20): Promise<Page<Match>> =>
		list<Match>(BASE_URL, { page, limit }),

	listAll: (limit = 100): Promise<Match[]> =>
		listAll<Match>(BASE_URL, {}, limit),

	getById: (id: number) =>
		request<Match>(`${BASE_URL}/${id}`),

	create: (data: CreateMatchPayload) =>
		request<{ id: number }>(BASE_URL, {
			method: 'POST',
			body: JSON.stringify(data),
		}),

	update: (id: number, data: UpdateMatchPayload) =>
		request<Match>(`${BASE_URL}/${id}`, {
			method: 'PATCH',
			body: JSON.stringify(data),
		}),

	delete: (id: number) =>
		request<void>(`${BASE_URL}/${id}`, {
			method: 'DELETE',
		}),
};
