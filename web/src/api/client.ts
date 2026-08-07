import type { Page } from './types';
import { token, clearAuth, authRequired } from '../auth';

export async function request<T>(path: string, options?: RequestInit): Promise<T> {
	const headers: Record<string, string> = { 'Content-Type': 'application/json' };
	if (token.value) headers['Authorization'] = `Bearer ${token.value}`;

	const res = await fetch(path, {
		headers: { ...headers, ...options?.headers },
		...options,
	});

	if (res.status === 204) return {} as T;

	if (res.status === 401) {
		clearAuth();
		authRequired.value = true;
		throw new Error('unauthorized');
	}

	if (!res.ok) {
		let message = `HTTP ${res.status}`;
		try {
			const body = await res.json();
			if (body?.error) message = body.error;
		} catch {
			/* response was not JSON */
		}
		throw new Error(message);
	}

	return res.json();
}

export interface ListParams {
	page?: number;
	limit?: number;
	[key: string]: string | number | undefined;
}

export async function list<T>(path: string, params?: ListParams): Promise<Page<T>> {
	const qs = new URLSearchParams();
	if (params) {
		for (const [key, value] of Object.entries(params)) {
			if (value !== undefined && value !== '') qs.set(key, String(value));
		}
	}

	const url = qs.size ? `${path}?${qs.toString()}` : path;
	return request<Page<T>>(url);
}

export async function listAll<T>(path: string, params?: ListParams, limit = 100): Promise<T[]> {
	const out: T[] = [];
	let page = 1;
	for (;;) {
		const res = await list<T>(path, { ...params, page, limit });
		out.push(...res.data);
		if (res.total_pages === 0 || page >= res.total_pages) break;
		page++;
	}
	return out;
}
