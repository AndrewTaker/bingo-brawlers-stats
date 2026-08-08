<script setup lang="ts">
import { computed } from 'vue';
import { Bar, Doughnut } from 'vue-chartjs';
import type { ChartData, ChartOptions } from 'chart.js';
import type { PlayerStats } from '../../api/stats';
import {
	conditionLabel,
	formatNumber,
	formatPercent,
	gameTypeLabel,
	palette,
} from './palette';
import StatCard from './StatCard.vue';
import Spoiler from '../Spoiler.vue';

const props = defineProps<{
	data: PlayerStats | null;
	loading: boolean;
	error: string | null;
}>();

const conditionChartData = computed<ChartData<'doughnut'>>(() => {
	const d = props.data;
	const wins = d?.overall.wins ?? 0;
	const losses = d?.overall.losses ?? 0;
	const draws = d?.overall.draws ?? 0;
	return {
		labels: ['Wins', 'Losses', 'Draws'],
		datasets: [
			{
				data: [wins, losses, draws],
				backgroundColor: [palette.win, palette.loss, palette.draw],
				borderWidth: 2,
				borderColor: '#fff',
			},
		],
	};
});

const seasonChartData = computed<ChartData<'bar'>>(() => ({
	labels: (props.data?.by_season ?? []).map((s) => `S${s.season.number}`),
	datasets: [
		{
			label: 'Wins',
			data: (props.data?.by_season ?? []).map((s) => s.wins),
			backgroundColor: palette.accent,
			borderRadius: 4,
		},
		{
			label: 'Losses',
			data: (props.data?.by_season ?? []).map((s) => s.losses),
			backgroundColor: palette.loss,
			borderRadius: 4,
		},
	],
}));

const topSquaresChartData = computed<ChartData<'bar'>>(() => {
	const top = (props.data?.top_squares ?? []).slice(0, 5);
	return {
		labels: top.map((s) => s.square.name),
		datasets: [
			{
				label: 'Completions',
				data: top.map((s) => s.count),
				backgroundColor: palette.majority,
				borderRadius: 4,
			},
		],
	};
});

const doughnutOptions: ChartOptions<'doughnut'> = {
	responsive: true,
	maintainAspectRatio: false,
	plugins: { legend: { position: 'bottom' } },
};

const barOptions: ChartOptions<'bar'> = {
	responsive: true,
	maintainAspectRatio: false,
	plugins: { legend: { position: 'top' } },
	scales: {
		y: { beginAtZero: true, ticks: { precision: 0 } },
	},
};

const lastMatches = computed(() => (props.data?.recent ?? []).slice(0, 5));

function formatDate(value: string): string {
	if (/^\d{4}-\d{2}-\d{2}$/.test(value)) return value;
	const d = new Date(value);
	if (Number.isNaN(d.getTime())) return value;
	return d.toLocaleDateString();
}

function resultClass(result: string): string {
	return result === 'W' ? 'result win' : result === 'L' ? 'result loss' : 'result draw';
}
</script>

<template>
	<p v-if="loading && !data" class="state">Loading player stats...</p>
	<p v-else-if="error && !data" class="state error">{{ error }}</p>
	<p v-else-if="!data" class="state">No data.</p>
	<template v-else>
		<p v-if="loading" class="state">Loading...</p>
		<div class="overview" :class="{ 'is-loading': loading }">
			<StatCard label="Matches" :value="String(data.overall.matches_played)" />
			<StatCard label="Record" :value="`${data.overall.wins}W – ${data.overall.losses}L`" :sub="`${data.overall.draws} draws`" spoiler />
			<StatCard label="Win Rate" :value="formatPercent(data.overall.win_rate)" spoiler />
			<StatCard label="Total Points" :value="String(data.overall.total_points)" spoiler />
			<StatCard label="Avg Points" :value="formatNumber(data.overall.avg_points_per_match)" spoiler />
			<StatCard label="Streak" :value="`${data.overall.current_win_streak}`" :sub="`best ${data.overall.best_win_streak}`" spoiler />
			<StatCard
				label="Favorite Square"
				:value="data.favorite_square?.square.name ?? '—'"
				:sub="data.favorite_square ? `${data.favorite_square.count} completions` : undefined"
				spoiler
			/>
		</div>

		<div class="charts" :class="{ 'is-loading': loading }">
			<div class="chart-box">
				<h4>Wins &amp; Losses by Season</h4>
				<Spoiler block class="chart">
					<Bar :data="seasonChartData" :options="barOptions" />
				</Spoiler>
			</div>
			<div class="chart-box">
				<h4>Overall Record</h4>
				<Spoiler block class="chart">
					<Doughnut :data="conditionChartData" :options="doughnutOptions" />
				</Spoiler>
			</div>
		</div>

		<Spoiler block :class="{ 'is-loading': loading }">
			<div v-if="data.by_condition.length" class="tags">
				<span v-for="c in data.by_condition" :key="c.condition" class="tag">
					{{ conditionLabel(c.condition) }}:
					<strong class="win">{{ c.wins }}W</strong> –
					<strong class="loss">{{ c.losses }}L</strong>
				</span>
				<span v-for="g in data.by_game_type" :key="g.game_type" class="tag">
					{{ gameTypeLabel(g.game_type) }}:
					<strong class="win">{{ g.wins }}W</strong> –
					<strong class="loss">{{ g.losses }}L</strong>
				</span>
			</div>
		</Spoiler>

		<div class="cols" :class="{ 'is-loading': loading }">
			<div class="col">
				<h4>Most Completed Squares</h4>
				<div class="chart small">
					<Bar :data="topSquaresChartData" :options="barOptions" />
				</div>
				<h4>Recent Form</h4>
				<Spoiler block>
					<div class="form">
						<span
							v-for="(r, i) in data.recent"
							:key="r.match_id + '-' + i"
							class="form-item"
							:title="`vs ${r.opponent.name} (S${r.season_number}) ${r.points_for}-${r.points_against}`"
						>
							<span :class="resultClass(r.result)">{{ r.result }}</span>
						</span>
					</div>
				</Spoiler>
			</div>

			<div class="col">
				<h4>Last 5 Matches</h4>
				<table class="table">
					<thead>
						<tr>
							<th>Result</th>
							<th>Opponent</th>
							<th>Points</th>
							<th>Season</th>
							<th>Played At</th>
						</tr>
					</thead>
					<tbody>
						<tr v-for="(r, i) in lastMatches" :key="r.match_id + '-' + i">
							<td><span :class="resultClass(r.result)" class="result">{{ r.result }}</span></td>
							<td class="name"><RouterLink :to="`/players/${r.opponent.id}`">{{ r.opponent.name }}</RouterLink></td>
							<td><Spoiler width="8ch">{{ r.points_for }}–{{ r.points_against }}</Spoiler></td>
							<td>S{{ r.season_number }}</td>
							<td>{{ formatDate(r.played_at) }}</td>
						</tr>
					</tbody>
				</table>
			</div>
		</div>
	</template>
</template>

<style scoped>
.state {
	color: #6b7280;
	margin: 0.5rem 0;
}
.state.error {
	color: #b91c1c;
}
.overview {
	display: grid;
	grid-template-columns: repeat(auto-fit, minmax(130px, 1fr));
	gap: 0.75rem;
	margin-bottom: 1rem;
}
.charts {
	display: grid;
	grid-template-columns: repeat(auto-fit, minmax(260px, 1fr));
	gap: 1.25rem;
	margin-bottom: 1rem;
}
.chart-box h4 {
	margin: 0 0 0.5rem;
	font-size: 0.8rem;
	color: #374151;
}
.chart {
	position: relative;
	height: 220px;
}
.is-loading {
	opacity: 0.55;
	transition: opacity 0.15s;
}
.chart.small {
	height: 200px;
}
.cols {
	display: grid;
	grid-template-columns: repeat(auto-fit, minmax(280px, 1fr));
	gap: 1.5rem;
	margin-top: 0.5rem;
}
.col h4 {
	margin: 0 0 0.5rem;
	font-size: 0.8rem;
	color: #374151;
}
.tags {
	display: flex;
	gap: 0.5rem;
	flex-wrap: wrap;
	margin-bottom: 1rem;
}
.tag {
	font-size: 0.8rem;
	background: #f9fafb;
	border: 1px solid #e5e7eb;
	border-radius: 999px;
	padding: 0.25rem 0.7rem;
	color: #4b5563;
}
.win {
	color: #16a34a;
}
.loss {
	color: #dc2626;
}
.form {
	display: flex;
	gap: 0.35rem;
	flex-wrap: wrap;
}
.form-item {
	display: inline-flex;
}
.result {
	display: inline-flex;
	align-items: center;
	justify-content: center;
	width: 1.6rem;
	height: 1.6rem;
	border-radius: 6px;
	font-size: 0.75rem;
	font-weight: 700;
	color: #fff;
}
.result.win {
	background: #4caf50;
}
.result.loss {
	background: #ef5350;
}
.result.draw {
	background: #90a4ae;
}
.table {
	width: 100%;
	border-collapse: collapse;
	font-size: 0.875rem;
}
.table th {
	text-align: left;
	font-size: 0.7rem;
	text-transform: uppercase;
	letter-spacing: 0.04em;
	color: #6b7280;
	padding: 0.35rem 0.5rem;
	border-bottom: 1px solid #e5e7eb;
}
.table td {
	padding: 0.4rem 0.5rem;
	border-bottom: 1px solid #f3f4f6;
}
.name {
	font-weight: 600;
	color: #111827;
}
</style>
