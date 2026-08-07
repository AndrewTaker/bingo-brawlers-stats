<script setup lang="ts">
import { computed, onMounted, ref } from 'vue';
import { Bar } from 'vue-chartjs';
import type { ChartData, ChartOptions } from 'chart.js';
import { statsApi, type SquareStats } from '../../api/stats';
import { formatDuration, gameTypeLabel, palette } from './palette';
import StatsCard from './StatsCard.vue';

const data = ref<SquareStats | null>(null);
const loading = ref(false);
const error = ref<string | null>(null);

onMounted(async () => {
	loading.value = true;
	try {
		data.value = await statsApi.getSquareStats();
	} catch (err: any) {
		error.value = err.message || 'Failed to load square stats';
	} finally {
		loading.value = false;
	}
});

const mostChartData = computed<ChartData<'bar'>>(() => {
	const top = (data.value?.most_completed ?? []).slice(0, 10);
	return {
		labels: top.map((e) => e.square.name),
		datasets: [
			{
				label: 'Completions',
				data: top.map((e) => e.count),
				backgroundColor: top.map((e) =>
					e.square.game_type === 'dlc' ? palette.dlc : palette.baseGame,
				),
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
	<StatsCard title="Square Stats">
		<p v-if="loading" class="state">Loading square stats...</p>
		<p v-else-if="error" class="state error">{{ error }}</p>
		<template v-else-if="data">
			<p class="overview">
				<strong>{{ data.total_squares }}</strong> squares ·
				<strong>{{ data.total_completions }}</strong> completions across all matches.
			</p>

			<div class="grid">
				<div class="col">
					<h4>Most Completed</h4>
					<div class="chart">
						<Bar :data="mostChartData" :options="chartOptions" />
					</div>
					<ul class="list">
						<li v-for="(e, i) in data.most_completed.slice(0, 5)" :key="e.square.id">
							<span class="rank">{{ i + 1 }}</span>
							<span class="name">{{ e.square.name }}</span>
							<span class="value">{{ e.count }}</span>
						</li>
					</ul>
				</div>

				<div class="col">
					<h4>Earliest in Match</h4>
					<p class="hint">Squares completed soonest after match start.</p>
					<ul class="list">
						<li v-for="(e, i) in data.earliest.slice(0, 8)" :key="e.square.id">
							<span class="rank">{{ i + 1 }}</span>
							<span class="name">{{ e.square.name }}</span>
							<span class="meta">
								{{ formatDuration(e.avg_timestamp_sec) }} avg
								<span v-if="e.first_count" class="first">{{ e.first_count }}× first</span>
							</span>
						</li>
					</ul>
				</div>

				<div class="col">
					<h4>Least Completed</h4>
					<p class="hint">Rarest squares, including never-completed.</p>
					<ul class="list">
						<li v-for="(e, i) in data.least_completed.slice(0, 8)" :key="e.square.id">
							<span class="rank">{{ i + 1 }}</span>
							<span class="name">{{ e.square.name }}</span>
							<span class="value">{{ e.count }}</span>
						</li>
					</ul>
				</div>
			</div>
		</template>
	</StatsCard>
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
	color: #6b7280;
	font-size: 0.9rem;
	margin: 0 0 1rem;
}
.overview strong {
	color: #111827;
}
.grid {
	display: grid;
	grid-template-columns: repeat(auto-fit, minmax(280px, 1fr));
	gap: 1.5rem;
}
.col h4 {
	margin: 0 0 0.5rem;
	font-size: 0.8rem;
	color: #374151;
}
.hint {
	margin: 0 0 0.5rem;
	font-size: 0.75rem;
	color: #9ca3af;
}
.chart {
	position: relative;
	height: 240px;
	margin-bottom: 1rem;
}
.list {
	list-style: none;
	margin: 0;
	padding: 0;
}
.list li {
	display: flex;
	align-items: baseline;
	gap: 0.5rem;
	padding: 0.35rem 0;
	border-bottom: 1px solid #f3f4f6;
	font-size: 0.85rem;
}
.rank {
	flex: none;
	width: 1.2rem;
	text-align: center;
	font-weight: 700;
	color: #9ca3af;
	font-size: 0.75rem;
}
.name {
	flex: 1;
	color: #111827;
	white-space: nowrap;
	overflow: hidden;
	text-overflow: ellipsis;
}
.value {
	flex: none;
	font-weight: 600;
	color: #6b7280;
}
.meta {
	flex: none;
	color: #6b7280;
	font-size: 0.75rem;
	text-align: right;
}
.first {
	display: inline-block;
	margin-left: 0.4rem;
	color: #b45309;
	font-weight: 600;
}
</style>
