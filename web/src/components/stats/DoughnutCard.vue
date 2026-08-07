<script setup lang="ts">
import { computed } from 'vue';
import { Doughnut } from 'vue-chartjs';
import type { ChartData, ChartOptions } from 'chart.js';
import StatsCard from './StatsCard.vue';

const props = defineProps<{
	title: string;
	labels: string[];
	values: number[];
	colors: string[];
}>();

const chartData = computed<ChartData<'doughnut'>>(() => ({
	labels: props.labels,
	datasets: [
		{
			data: props.values,
			backgroundColor: props.colors,
			borderWidth: 2,
			borderColor: '#fff',
		},
	],
}));

const options: ChartOptions<'doughnut'> = {
	responsive: true,
	maintainAspectRatio: false,
	plugins: {
		legend: {
			position: 'bottom',
			labels: { boxWidth: 12, padding: 12 },
		},
	},
};
</script>

<template>
	<StatsCard :title="title">
		<div class="chart">
			<Doughnut :data="chartData" :options="options" />
		</div>
	</StatsCard>
</template>

<style scoped>
.chart {
	position: relative;
	height: 220px;
}
</style>
