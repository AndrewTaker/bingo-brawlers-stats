<script setup lang="ts">
import { computed, ref, watch } from 'vue';
import { Doughnut } from 'vue-chartjs';
import type { ChartData, ChartOptions } from 'chart.js';
import { statsApi, type HeadToHead } from '../../api/stats';
import type { Player } from '../../api/types';
import { formatDuration, palette } from './palette';
import Spoiler from '../Spoiler.vue';
import StatsCard from './StatsCard.vue';

const props = defineProps<{ players: Player[] }>();

const playerOneId = ref<number>(0);
const playerTwoId = ref<number>(0);
const data = ref<HeadToHead | null>(null);
const loading = ref(false);
const error = ref<string | null>(null);

watch(
	() => props.players,
	(players) => {
		if (!playerOneId.value && players.length) playerOneId.value = players[0]?.id ?? 0;
		if (!playerTwoId.value && players.length > 1) playerTwoId.value = players[1]?.id ?? 0;
	},
	{ immediate: true },
);

watch(
	[playerOneId, playerTwoId],
	() => {
		if (playerOneId.value && playerTwoId.value && playerOneId.value !== playerTwoId.value) {
			load();
		}
	},
	{ immediate: true },
);

async function load() {
	loading.value = true;
	error.value = null;
	try {
		data.value = await statsApi.getHeadToHead(playerOneId.value, playerTwoId.value);
	} catch (err: any) {
		error.value = err.message || 'Failed to load head-to-head';
	} finally {
		loading.value = false;
	}
}

const playerOneName = computed(
	() => props.players.find((p) => p.id === playerOneId.value)?.name ?? 'Player 1',
);
const playerTwoName = computed(
	() => props.players.find((p) => p.id === playerTwoId.value)?.name ?? 'Player 2',
);

const chartData = computed<ChartData<'doughnut'>>(() => {
	const d = data.value;
	return {
		labels: d ? [d.player_one.name, d.player_two.name, 'Draws'] : [],
		datasets: [
			{
				data: d ? [d.overall.player_one_wins, d.overall.player_two_wins, d.overall.draws] : [],
				backgroundColor: [palette.accent, palette.win, palette.draw],
				borderWidth: 2,
				borderColor: '#fff',
			},
		],
	};
});

const chartOptions: ChartOptions<'doughnut'> = {
	responsive: true,
	maintainAspectRatio: false,
	plugins: { legend: { position: 'bottom' } },
};
</script>

<template>
	<StatsCard title="Player vs Player">
		<div class="filters">
			<select v-model.number="playerOneId">
				<option :value="0" disabled>Select player...</option>
				<option
					v-for="p in players"
					:key="p.id"
					:value="p.id"
					:disabled="p.id === playerTwoId"
				>
					{{ p.name }}
				</option>
			</select>
			<span class="vs">vs</span>
			<select v-model.number="playerTwoId">
				<option :value="0" disabled>Select player...</option>
				<option
					v-for="p in players"
					:key="p.id"
					:value="p.id"
					:disabled="p.id === playerOneId"
				>
					{{ p.name }}
				</option>
			</select>
		</div>

		<p v-if="loading && !data" class="state">Loading head-to-head...</p>
		<p v-else-if="error && !data" class="state error">{{ error }}</p>
		<template v-else-if="data">
			<p v-if="loading" class="state">Loading...</p>
			<div class="grid" :class="{ 'is-loading': loading }">
				<Spoiler block class="chart">
					<Doughnut :data="chartData" :options="chartOptions" />
				</Spoiler>

				<div class="summary">
					<div class="row">
						<span class="label">Meetings</span>
						<span class="value">{{ data.overall.meetings }}</span>
					</div>
					<div class="row">
						<span class="label">{{ playerOneName }}</span>
						<span class="value"><Spoiler width="4ch">{{ data.overall.player_one_wins }}W</Spoiler></span>
					</div>
					<div class="row">
						<span class="label">{{ playerTwoName }}</span>
						<span class="value"><Spoiler width="4ch">{{ data.overall.player_two_wins }}W</Spoiler></span>
					</div>
					<div class="row">
						<span class="label">Draws</span>
						<span class="value"><Spoiler width="4ch">{{ data.overall.draws }}</Spoiler></span>
					</div>
					<div class="row">
						<span class="label">Points</span>
						<span class="value"
							><Spoiler width="10ch">{{ data.overall.player_one_points }} – {{ data.overall.player_two_points }}</Spoiler></span
						>
					</div>
					<div class="row">
						<span class="label">Avg Duration</span>
						<span class="value">{{ formatDuration(data.overall.avg_duration_sec) }}</span>
					</div>
				</div>
			</div>

			<table v-if="data.by_season.length" class="table" :class="{ 'is-loading': loading }">
				<thead>
					<tr>
						<th>Season</th>
						<th>{{ data.player_one.name }}</th>
						<th>{{ data.player_two.name }}</th>
						<th>Draws</th>
						<th>Meetings</th>
					</tr>
				</thead>
				<tbody>
					<tr v-for="row in data.by_season" :key="row.season.id">
						<td>Season {{ row.season.number }}</td>
						<td class="win"><Spoiler width="4ch">{{ row.player_one_wins }}W</Spoiler></td>
						<td class="win"><Spoiler width="4ch">{{ row.player_two_wins }}W</Spoiler></td>
						<td><Spoiler width="4ch">{{ row.draws }}</Spoiler></td>
						<td>{{ row.meetings }}</td>
					</tr>
				</tbody>
			</table>
			<p v-else class="state">These two have never faced each other.</p>
		</template>
	</StatsCard>
</template>

<style scoped>
.filters {
	display: flex;
	align-items: center;
	gap: 0.75rem;
	margin-bottom: 1rem;
	flex-wrap: wrap;
}
.vs {
	font-size: 0.8rem;
	font-weight: 600;
	color: #9ca3af;
	text-transform: uppercase;
}
.state {
	color: #6b7280;
	margin: 0.5rem 0;
}
.state.error {
	color: #b91c1c;
}
.grid {
	display: grid;
	grid-template-columns: repeat(auto-fit, minmax(220px, 1fr));
	gap: 1rem;
	align-items: center;
}
.chart {
	position: relative;
	height: 210px;
}
.is-loading {
	opacity: 0.55;
	transition: opacity 0.15s;
}
.summary {
	display: flex;
	flex-direction: column;
	gap: 0.4rem;
}
.row {
	display: flex;
	justify-content: space-between;
	font-size: 0.875rem;
	padding: 0.25rem 0;
	border-bottom: 1px dashed #e5e7eb;
}
.label {
	color: #6b7280;
}
.value {
	font-weight: 600;
	color: #111827;
}
.table {
	width: 100%;
	border-collapse: collapse;
	font-size: 0.875rem;
	margin-top: 1rem;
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
.win {
	color: #16a34a;
	font-weight: 600;
}
</style>
