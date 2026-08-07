<script setup lang="ts">
import type { Overview } from '../../api/stats';
import { formatDuration } from './palette';
import StatCard from './StatCard.vue';

defineProps<{ overview: Overview }>();
</script>

<template>
	<div class="grid">
		<StatCard label="Players" :value="String(overview.total_players)" />
		<StatCard label="Matches" :value="String(overview.total_matches)" />
		<StatCard label="Scores" :value="String(overview.total_scores)" />
		<StatCard label="Seasons" :value="String(overview.total_seasons)" />
		<StatCard
			label="Avg Match Duration"
			:value="formatDuration(overview.avg_duration_sec)"
		/>
		<StatCard
			label="Total Play Time"
			:value="formatDuration(overview.total_duration_sec)"
		/>
	</div>
</template>

<style scoped>
.grid {
	display: grid;
	grid-template-columns: repeat(auto-fit, minmax(150px, 1fr));
	gap: 1rem;
}
</style>
