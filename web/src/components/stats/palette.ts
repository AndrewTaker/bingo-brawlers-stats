export const palette = {
	win: '#4caf50',
	loss: '#ef5350',
	draw: '#90a4ae',
	line: '#42a5f5',
	majority: '#ffa726',
	baseGame: '#66bb6a',
	dlc: '#ab47bc',
	mixed: '#ffd54f',
	unknown: '#bdbdbd',
	accent: '#5c6bc0',
	grid: '#e0e0e0',
};

export function conditionLabel(condition: string): string {
	switch (condition) {
		case 'line':
			return 'Line';
		case 'majority':
			return 'Majority';
		default:
			return condition;
	}
}

export function gameTypeLabel(gameType: string): string {
	switch (gameType) {
		case 'base_game':
			return 'Base Game';
		case 'dlc':
			return 'DLC';
		case 'mixed':
			return 'Mixed';
		default:
			return gameType;
	}
}

export function formatNumber(value: number): string {
	return value.toFixed(2).replace(/\.?0+$/, '');
}

export function formatDuration(seconds: number): string {
	if (!seconds) return '0s';
	const h = Math.floor(seconds / 3600);
	const m = Math.floor((seconds % 3600) / 60);
	const s = seconds % 60;
	if (h > 0) return `${h}h ${m}m`;
	if (m > 0) return `${m}m ${formatNumber(s)}s`;
	return `${formatNumber(s)}s`;
}

export const EMPTY_TIME_MASK = '__:__:__';

export function formatTimeMask(digits: string): string {
	const d = digits.replace(/\D/g, '').slice(0, 6).padEnd(6, '_');
	return `${d.slice(0, 2)}:${d.slice(2, 4)}:${d.slice(4, 6)}`;
}

// formatClock renders seconds as HH:MM:SS (e.g. 3774 -> "01:02:54").
export function formatClock(seconds: number): string {
	const s = Math.max(0, Math.floor(seconds));
	const h = Math.floor(s / 3600);
	const m = Math.floor((s % 3600) / 60);
	const sec = s % 60;
	const pad = (n: number) => String(n).padStart(2, '0');
	return `${pad(h)}:${pad(m)}:${pad(sec)}`;
}

// parseClock accepts "01:02:54", "02:54", or "54" (seconds) and returns the
// total number of seconds, or null if the input is not a valid time.
export function parseClock(input: string): number | null {
	const parts = input.trim().split(':');
	const nums = parts.map((p) => Number(p.trim()));
	if (nums.some((n) => !Number.isFinite(n) || n < 0)) return null;

	if (nums.length === 1) {
		return Math.floor(nums[0]!);
	}
	if (nums.length === 2) {
		const minutes = nums[0]!;
		const seconds = nums[1]!;
		if (seconds > 59) return null;
		return Math.floor(minutes * 60 + seconds);
	}
	if (nums.length === 3) {
		const hours = nums[0]!;
		const minutes = nums[1]!;
		const seconds = nums[2]!;
		if (minutes > 59 || seconds > 59) return null;
		return Math.floor(hours * 3600 + minutes * 60 + seconds);
	}

	return null;
}

// parseClockStrict requires an exact "HH:MM:SS" format with two zero-padded
// digits per part (e.g. "01:02:54") and returns the total seconds, or null.
export function parseClockStrict(input: string): number | null {
	const value = input.trim();
	const m = /^(\d{2}):(\d{2}):(\d{2})$/.exec(value);
	if (!m) return null;
	const hours = Number(m[1]);
	const minutes = Number(m[2]);
	const seconds = Number(m[3]);
	if (minutes > 59 || seconds > 59) return null;
	return hours * 3600 + minutes * 60 + seconds;
}

export function formatPercent(value: number): string {
	return `${Math.round(value * 100)}%`;
}
