import { list, listAll, request } from './client';
import type { Page, Square } from './types';

export interface CreateSquarePayload {
	name: string;
	game_type: 'base_game' | 'dlc';
}

export interface UpdateSquarePayload {
	name?: string;
	game_type?: 'base_game' | 'dlc';
}

const BASE_URL = '/api/v1/squares';

export const squaresApi = {
	getAll: (page = 1, limit = 20): Promise<Page<Square>> =>
		list<Square>(BASE_URL, { page, limit }),

	listAll: (limit = 100): Promise<Square[]> =>
		listAll<Square>(BASE_URL, {}, limit),

	getById: (id: number) =>
		request<Square>(`${BASE_URL}/${id}`),

	create: (data: CreateSquarePayload) =>
		request<{ id: number }>(BASE_URL, {
			method: 'POST',
			body: JSON.stringify(data),
		}),

	update: (id: number, data: UpdateSquarePayload) =>
		request<Square>(`${BASE_URL}/${id}`, {
			method: 'PATCH',
			body: JSON.stringify(data),
		}),

	delete: (id: number) =>
		request<void>(`${BASE_URL}/${id}`, {
			method: 'DELETE',
		}),
};
