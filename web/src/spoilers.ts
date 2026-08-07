import { ref } from 'vue';

const STORAGE_KEY = 'bb-spoilers';

export const spoilersOn = ref(
	typeof localStorage !== 'undefined' && localStorage.getItem(STORAGE_KEY) === '1',
);

export function toggleSpoilers(): void {
	spoilersOn.value = !spoilersOn.value;
	localStorage.setItem(STORAGE_KEY, spoilersOn.value ? '1' : '0');
}
