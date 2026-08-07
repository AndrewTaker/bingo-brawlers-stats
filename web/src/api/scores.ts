import { list, listAll, request } from './client';
import type { Page, Score } from './types';

export interface CreateScorePayload {
	match_id: number;
	player_id: number;
	square_id: number;
	timestamp: number;
}

export interface UpdateScorePayload {
	player_id?: number;
	square_id?: number;
	timestamp?: number;
}

const BASE_URL = '/api/v1/scores';

export const scoresApi = {
	getAll: (page = 1, limit = 20, matchId?: number): Promise<Page<Score>> =>
		list<Score>(BASE_URL, { page, limit, match_id: matchId }),

	listAll: (limit = 100): Promise<Score[]> =>
		listAll<Score>(BASE_URL, {}, limit),

	getById: (id: number) =>
		request<Score>(`${BASE_URL}/${id}`),

	create: (data: CreateScorePayload) =>
		request<{ id: number }>(BASE_URL, {
			method: 'POST',
			body: JSON.stringify(data),
		}),

	update: (id: number, data: UpdateScorePayload) =>
		request<Score>(`${BASE_URL}/${id}`, {
			method: 'PATCH',
			body: JSON.stringify(data),
		}),

	delete: (id: number) =>
		request<void>(`${BASE_URL}/${id}`, {
			method: 'DELETE',
		}),
};
