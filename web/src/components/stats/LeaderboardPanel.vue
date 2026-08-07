<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue';
import { Bar } from 'vue-chartjs';
import type { ChartData, ChartOptions } from 'chart.js';
import { statsApi, type Leaderboard, type SeasonRef } from '../../api/stats';
import { formatPercent, palette } from './palette';
import Spoiler from '../Spoiler.vue';
import StatsCard from './StatsCard.vue';

const props = defineProps<{ seasons: SeasonRef[] }>();

const seasonId = ref<number>(0);
const sort = ref<string>('wins');
const data = ref<Leaderboard | null>(null);
const loading = ref(false);
const error = ref<string | null>(null);

async function load() {
	loading.value = true;
	error.value = null;
	try {
		data.value = await statsApi.getLeaderboard({
			seasonId: seasonId.value || undefined,
			sort: sort.value as 'wins' | 'win_rate' | 'points' | 'matches',
		});
	} catch (err: any) {
		error.value = err.message || 'Failed to load leaderboard';
	} finally {
		loading.value = false;
	}
}

onMounted(load);
watch([seasonId, sort], load);

const chartData = computed<ChartData<'bar'>>(() => {
	const top = (data.value?.data ?? []).slice(0, 10);
	return {
		labels: top.map((e) => e.player.name),
		datasets: [
			{
				label: 'Wins',
				data: top.map((e) => e.wins),
				backgroundColor: palette.win,
				borderRadius: 4,
			},
		],
	};
});

const chartOptions: ChartOptions<'bar'> = {
	indexAxis: 'y',
	responsive: true,
	maintainAspectRatio: false,
	plugins: { legend: { display: false } },
	scales: {
		x: { beginAtZero: true, ticks: { precision: 0 } },
	},
};
</script>

<template>
	<StatsCard title="Leaderboard">
		<div class="filters">
			<select v-model.number="seasonId">
				<option :value="0">All Seasons</option>
				<option v-for="s in seasons" :key="s.id" :value="s.id">
					Season {{ s.number }}
				</option>
			</select>
			<select v-model="sort">
				<option value="wins">Most Wins</option>
				<option value="win_rate">Win Rate</option>
				<option value="points">Most Points</option>
				<option value="matches">Most Matches</option>
			</select>
		</div>

		<p v-if="loading && !data" class="state">Loading leaderboard...</p>
		<p v-else-if="error && !data" class="state error">{{ error }}</p>
		<template v-else-if="data">
			<p v-if="loading" class="state">Loading...</p>
			<Spoiler block class="chart" :class="{ 'is-loading': loading }">
				<Bar :data="chartData" :options="chartOptions" />
			</Spoiler>

			<table class="table" :class="{ 'is-loading': loading }">
				<thead>
					<tr>
						<th>#</th>
						<th>Player</th>
						<th>Played</th>
						<th>W</th>
						<th>L</th>
						<th>Win Rate</th>
						<th>Points</th>
						<th>Streak</th>
					</tr>
				</thead>
				<tbody>
					<tr v-for="(entry, i) in data.data" :key="entry.player.id">
						<td>{{ i + 1 }}</td>
						<td class="name"><RouterLink :to="`/players/${entry.player.id}`">{{ entry.player.name }}</RouterLink></td>
						<td>{{ entry.matches_played }}</td>
						<td class="win"><Spoiler width="4ch">{{ entry.wins }}</Spoiler></td>
						<td class="loss"><Spoiler width="4ch">{{ entry.losses }}</Spoiler></td>
						<td><Spoiler width="7ch">{{ formatPercent(entry.win_rate) }}</Spoiler></td>
						<td><Spoiler width="7ch">{{ entry.total_points }}</Spoiler></td>
						<td><Spoiler width="14ch">{{ entry.current_win_streak }} / best {{ entry.best_win_streak }}</Spoiler></td>
					</tr>
				</tbody>
			</table>
		</template>
	</StatsCard>
</template>

<style scoped>
.filters {
	display: flex;
	gap: 0.75rem;
	margin-bottom: 1rem;
	flex-wrap: wrap;
}
.state {
	color: #6b7280;
	margin: 0.5rem 0;
}
.state.error {
	color: #b91c1c;
}
.chart {
	position: relative;
	height: 240px;
	margin-bottom: 1rem;
}
.is-loading {
	opacity: 0.55;
	transition: opacity 0.15s;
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
	padding: 0.4rem 0.5rem;
	border-bottom: 1px solid #e5e7eb;
}
.table td {
	padding: 0.45rem 0.5rem;
	border-bottom: 1px solid #f3f4f6;
}
.name {
	font-weight: 600;
	color: #111827;
}
.win {
	color: #16a34a;
	font-weight: 600;
}
.loss {
	color: #dc2626;
}
</style>
