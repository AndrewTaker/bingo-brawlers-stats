import { ref } from 'vue';
import type { User } from './api/types';

const TOKEN_KEY = 'bb-token';
const USER_KEY = 'bb-user';

function readStoredUser(): User | null {
	try {
		const raw = localStorage.getItem(USER_KEY);
		return raw ? (JSON.parse(raw) as User) : null;
	} catch {
		return null;
	}
}

export const token = ref<string | null>(localStorage.getItem(TOKEN_KEY));
export const currentUser = ref<User | null>(readStoredUser());
export const authRequired = ref(false);

export function isAuthed(): boolean {
	return currentUser.value !== null;
}

export function isSuperuser(): boolean {
	return currentUser.value?.is_superuser === true;
}

export function setAuth(t: string, u: User): void {
	token.value = t;
	currentUser.value = u;
	authRequired.value = false;
	localStorage.setItem(TOKEN_KEY, t);
	localStorage.setItem(USER_KEY, JSON.stringify(u));
}

export function clearAuth(): void {
	token.value = null;
	currentUser.value = null;
	authRequired.value = false;
	localStorage.removeItem(TOKEN_KEY);
	localStorage.removeItem(USER_KEY);
}
