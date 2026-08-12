<script setup lang="ts">
import { computed, onMounted, ref } from 'vue';
import { RouterLink, useRoute } from 'vue-router';
import { Line } from 'vue-chartjs';
import type { ChartData, ChartOptions } from 'chart.js';
import { matchesApi } from '../api/matches';
import { scoresApi } from '../api/scores';
import type { Match, Score } from '../api/types';
import Spoiler from '../components/Spoiler.vue';
import {
	conditionLabel,
	formatClock,
	gameTypeLabel,
	palette,
} from '../components/stats/palette';

interface RacePoint {
	x: number;
	y: number;
	square?: string;
}

const route = useRoute();
const matchId = Number(route.params.id);

const match = ref<Match | null>(null);
const scores = ref<Score[]>([]);
const loading = ref(true);
const error = ref<string | null>(null);

const sortedScores = computed(() =>
	[...scores.value].sort((a, b) => a.timestamp - b.timestamp),
);

const scoreSeries = computed(() => {
	const m = match.value;
	if (!m) {
		return { p1: [], p2: [] } as {
			p1: RacePoint[];
			p2: RacePoint[];
		};
	}
	const p1: RacePoint[] = [{ x: 0, y: 0 }];
	const p2: RacePoint[] = [{ x: 0, y: 0 }];
	let c1 = 0;
	let c2 = 0;
	for (const s of sortedScores.value) {
		if (s.player.id === m.player_one.id) p1.push({ x: s.timestamp, y: ++c1, square: s.square.name });
		else p2.push({ x: s.timestamp, y: ++c2, square: s.square.name });
	}
	if (m.duration > 0) {
		const last1 = p1[p1.length - 1]!;
		const last2 = p2[p2.length - 1]!;
		if (last1.x < m.duration) p1.push({ x: m.duration, y: c1 });
		if (last2.x < m.duration) p2.push({ x: m.duration, y: c2 });
	}
	return { p1, p2 };
});

const chartData = computed<ChartData<'line'>>(() => {
	const m = match.value;
	const p1Name = m?.player_one.name ?? 'Player 1';
	const p2Name = m?.player_two.name ?? 'Player 2';
	return {
		datasets: [
			{
				label: p1Name,
				data: scoreSeries.value.p1,
				borderColor: palette.baseGame,
				backgroundColor: palette.baseGame,
				pointRadius: 4,
				pointHoverRadius: 6,
				borderWidth: 2.5,
				tension: 0,
				stepped: 'after',
				fill: false,
			},
			{
				label: p2Name,
				data: scoreSeries.value.p2,
				borderColor: palette.dlc,
				backgroundColor: palette.dlc,
				pointRadius: 4,
				pointHoverRadius: 6,
				borderWidth: 2.5,
				tension: 0,
				stepped: 'after',
				fill: false,
			},
		],
	};
});

const chartOptions = computed<ChartOptions<'line'>>(() => ({
	responsive: true,
	maintainAspectRatio: false,
	interaction: { mode: 'nearest', intersect: false },
	scales: {
		x: {
			type: 'linear',
			min: 0,
			max: match.value?.duration ?? undefined,
			ticks: {
				color: '#9aa0a6',
				callback: (value) => formatClock(Number(value)),
			},
			title: { display: true, text: 'Match time (HH:MM:SS)', color: '#9aa0a6' },
			grid: { color: '#2a2e37' },
		},
		y: {
			beginAtZero: true,
			ticks: { color: '#9aa0a6', precision: 0, stepSize: 1 },
			title: { display: true, text: 'Cumulative squares completed', color: '#9aa0a6' },
			grid: { color: '#2a2e37' },
		},
	},
	plugins: {
		legend: {
			position: 'bottom',
			labels: { color: '#e8e8e8', font: { size: 13 } },
		},
		tooltip: {
			callbacks: {
				title: (items) => formatClock(Number(items[0]?.parsed.x ?? 0)),
				label: (ctx) => {
					if (ctx.parsed.y == null) return '';
					const lines = [`${ctx.dataset.label}: ${ctx.parsed.y} squares`];
					const square = (ctx.raw as { square?: string })?.square;
					if (square) lines.push(square);
					return lines;
				},
			},
		},
	},
}));

async function load() {
	loading.value = true;
	error.value = null;
	try {
		const [m, res] = await Promise.all([
			matchesApi.getById(matchId),
			scoresApi.getAll(1, 100, matchId),
		]);
		match.value = m;
		scores.value = res.data;
	} catch (err: any) {
		error.value = err.message || 'Failed to load match';
	} finally {
		loading.value = false;
	}
}

onMounted(load);
</script>

<template>
	<div>
		<h1>{{ match?.player_one.name ?? 'Match' }} vs {{ match?.player_two.name ?? '' }}</h1>
		<p>
			<RouterLink to="/matches">&larr; Back to matches</RouterLink>
		</p>

		<p v-if="loading">Loading match...</p>
		<p v-else-if="error" style="color: red;">{{ error }}</p>

		<template v-else-if="match">
			<p>
				Season {{ match.season.number }} &middot; {{ gameTypeLabel(match.game_type) }} &middot;
				{{ conditionLabel(match.win_condition) }} &middot; Duration {{ formatClock(match.duration) }}
				&middot; Played {{ match.played_at }}
			</p>
			<p>
				Winner:
				<Spoiler width="14ch">{{ match.winner?.name || '—' }}</Spoiler>
			</p>

			<h2>Score</h2>
			<p>
				{{ match.player_one.name }} (<Spoiler width="4ch">{{ match.player_one.points }}</Spoiler>) vs
				{{ match.player_two.name }} (<Spoiler width="4ch">{{ match.player_two.points }}</Spoiler>)
			</p>

			<div class="race-card">
				<h3>Bingo Race &mdash; Squares Completed Over Time</h3>
				<p class="race-sub">Match {{ matchId }} &middot; cumulative squares per player</p>
				<Spoiler block class="race-chart">
					<Line :data="chartData" :options="chartOptions" />
				</Spoiler>
			</div>

			<h2>Timeline</h2>
			<table class="table">
				<thead>
					<tr>
						<th>Time</th>
						<th>Player</th>
						<th>Square</th>
					</tr>
				</thead>
				<tbody>
					<tr v-for="score in sortedScores" :key="score.id">
						<td>{{ formatClock(score.timestamp) }}</td>
						<td>{{ score.player.name }}</td>
						<td>{{ score.square.name }}</td>
					</tr>
				</tbody>
			</table>
			<p v-if="!sortedScores.length" class="state">No scores recorded for this match.</p>
		</template>
	</div>
</template>

<style scoped>
.race-card {
	background: #171a21;
	border-radius: 12px;
	padding: 20px;
	max-width: 900px;
	margin: 0.75rem 0;
}
.race-card h3 {
	margin: 0 0 4px 0;
	font-size: 20px;
	color: #e8e8e8;
}
.race-sub {
	margin: 0 0 20px 0;
	color: #9aa0a6;
	font-size: 13px;
}
.race-chart {
	position: relative;
	height: 380px;
}
.table {
	width: 100%;
	border-collapse: collapse;
	font-size: 0.875rem;
	margin: 0.75rem 0;
}
.table th {
	text-align: left;
	font-size: 0.7rem;
	text-transform: uppercase;
	letter-spacing: 0.04em;
	color: #6b7280;
	padding: 0.4rem 0.5rem;
	border-bottom: 1px solid #e5e7eb;
}
.table td {
	padding: 0.4rem 0.5rem;
	border-bottom: 1px solid #f3f4f6;
}
.state {
	color: #6b7280;
	margin: 0.5rem 0;
}
</style>
