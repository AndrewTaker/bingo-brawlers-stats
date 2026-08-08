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
	if (!m) return [] as { x: number; p1: number; p2: number }[];
	const out: { x: number; p1: number; p2: number }[] = [{ x: 0, p1: 0, p2: 0 }];
	let p1 = 0;
	let p2 = 0;
	for (const s of sortedScores.value) {
		if (s.player.id === m.player_one.id) p1 += 1;
		else p2 += 1;
		out.push({ x: s.timestamp, p1, p2 });
	}
	if (m.duration > 0) out.push({ x: m.duration, p1, p2 });
	return out;
});

const chartData = computed<ChartData<'line'>>(() => {
	const m = match.value;
	const p1Name = m?.player_one.name ?? 'Player 1';
	const p2Name = m?.player_two.name ?? 'Player 2';
	return {
		datasets: [
			{
				label: p1Name,
				data: scoreSeries.value.map((s) => ({ x: s.x, y: s.p1 })),
				borderColor: palette.baseGame,
				backgroundColor: 'rgba(102, 187, 106, 0.3)',
				pointRadius: 3,
				tension: 0,
				stepped: 'after',
				fill: 'origin',
			},
			{
				label: p2Name,
				data: scoreSeries.value.map((s) => ({ x: s.x, y: s.p2 })),
				borderColor: palette.dlc,
				backgroundColor: 'rgba(171, 71, 188, 0.3)',
				pointRadius: 3,
				tension: 0,
				stepped: 'after',
				fill: 'origin',
			},
		],
	};
});

const chartOptions = computed<ChartOptions<'line'>>(() => ({
	responsive: true,
	maintainAspectRatio: false,
	scales: {
		x: {
			type: 'linear',
			min: 0,
			max: match.value?.duration ?? undefined,
			ticks: {
				callback: (value) => formatClock(Number(value)),
			},
			title: { display: true, text: 'Match time' },
		},
		y: {
			beginAtZero: true,
			ticks: { stepSize: 1 },
			title: { display: true, text: 'Points' },
		},
	},
	plugins: {
		legend: { position: 'bottom' },
		tooltip: {
			callbacks: {
				title: (items) => formatClock(Number(items[0]?.parsed.x ?? 0)),
				label: (ctx) =>
					ctx.parsed.y == null ? '' : `${ctx.dataset.label}: ${ctx.parsed.y} pts`,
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

			<h2>Points over time</h2>
			<div class="chart-wrap">
				<Spoiler block class="chart">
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
.chart-wrap {
	margin: 0.75rem 0;
}
.chart {
	position: relative;
	height: 240px;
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
