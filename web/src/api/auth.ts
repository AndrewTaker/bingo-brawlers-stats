import type { User } from './types';
import { request } from './client';

export interface LoginResponse {
	token: string;
	user: User;
}

export interface CreateUserPayload {
	username: string;
	password: string;
	is_superuser?: boolean;
}

export const authApi = {
	async login(username: string, password: string): Promise<LoginResponse> {
		return request<LoginResponse>('/api/v1/auth/login', {
			method: 'POST',
			body: JSON.stringify({ username, password }),
		});
	},
	async me(): Promise<User> {
		return request<User>('/api/v1/users/me');
	},
};

export const usersApi = {
	async getAll(): Promise<{ data: User[] }> {
		return request<{ data: User[] }>('/api/v1/users');
	},
	async create(payload: CreateUserPayload): Promise<User> {
		return request<User>('/api/v1/users', {
			method: 'POST',
			body: JSON.stringify(payload),
		});
	},
};
