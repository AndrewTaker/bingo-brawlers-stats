import { list, listAll, request } from './client';
import type { Page, Player } from './types';

export interface CreatePlayerPayload {
	name: string;
	twitch_url?: string | null;
	country?: string | null;
}

export interface UpdatePlayerPayload {
	name?: string;
	twitch_url?: string | null;
	country?: string | null;
}

const BASE_URL = '/api/v1/players';

export const playersApi = {
	getAll: (page = 1, limit = 20): Promise<Page<Player>> =>
		list<Player>(BASE_URL, { page, limit }),

	listAll: (limit = 100): Promise<Player[]> =>
		listAll<Player>(BASE_URL, {}, limit),

	getById: (id: number) =>
		request<Player>(`${BASE_URL}/${id}`),

	create: (data: CreatePlayerPayload) =>
		request<{ id: number }>(BASE_URL, {
			method: 'POST',
			body: JSON.stringify(data),
		}),

	update: (id: number, data: UpdatePlayerPayload) =>
		request<Player>(`${BASE_URL}/${id}`, {
			method: 'PATCH',
			body: JSON.stringify(data),
		}),

	delete: (id: number) =>
		request<void>(`${BASE_URL}/${id}`, {
			method: 'DELETE',
		}),
};
