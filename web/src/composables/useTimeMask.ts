import type { Ref } from 'vue';
import { EMPTY_TIME_MASK, formatTimeMask } from '../components/stats/palette';

export function useTimeMask(model: Ref<string>) {
	function onTimeInput(event: Event) {
		const input = event.target as HTMLInputElement;
		const raw = input.value;
		const caret = input.selectionStart ?? raw.length;
		const digitsBeforeCaret = raw.slice(0, caret).replace(/\D/g, '').length;
		const formatted = formatTimeMask(raw);
		input.value = formatted;
		model.value = formatted;
		let pos = 0;
		let seen = 0;
		while (pos < formatted.length && seen < digitsBeforeCaret) {
			if (/\d/.test(formatted.charAt(pos))) seen++;
			pos++;
		}
		input.setSelectionRange(pos, pos);
	}

	return { onTimeInput };
}

export { EMPTY_TIME_MASK, formatTimeMask };
