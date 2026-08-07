import { list, listAll, request } from './client';
import type { Page, Season } from './types';

export interface CreateSeasonPayload {
	number: number;
}

export interface UpdateSeasonPayload {
	number?: number;
}

const BASE_URL = '/api/v1/seasons';

export const seasonsApi = {
	getAll: (page = 1, limit = 20): Promise<Page<Season>> =>
		list<Season>(BASE_URL, { page, limit }),

	listAll: (limit = 100): Promise<Season[]> =>
		listAll<Season>(BASE_URL, {}, limit),

	getById: (id: number) =>
		request<Season>(`${BASE_URL}/${id}`),

	create: (data: CreateSeasonPayload) =>
		request<{ id: number }>(BASE_URL, {
			method: 'POST',
			body: JSON.stringify(data),
		}),

	update: (id: number, data: UpdateSeasonPayload) =>
		request<Season>(`${BASE_URL}/${id}`, {
			method: 'PATCH',
			body: JSON.stringify(data),
		}),

	delete: (id: number) =>
		request<void>(`${BASE_URL}/${id}`, {
			method: 'DELETE',
		}),
};
