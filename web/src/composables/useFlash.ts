import { ref } from 'vue';

export interface Flash {
	type: 'success' | 'error';
	text: string;
}

const autoClearMs = 4000;

export function useFlash() {
	const flash = ref<Flash | null>(null);
	let timer: ReturnType<typeof setTimeout> | undefined;

	function flashMessage(type: Flash['type'], text: string) {
		flash.value = { type, text };
		clearTimeout(timer);
		timer = setTimeout(() => {
			flash.value = null;
		}, autoClearMs);
	}

	return { flash, flashMessage };
}
