<script setup lang="ts">
import { ref, watch } from 'vue';
import { statsApi, type PlayerStats } from '../../api/stats';
import type { Player } from '../../api/types';
import StatsCard from './StatsCard.vue';
import PlayerStatsDisplay from './PlayerStatsDisplay.vue';

const props = defineProps<{ players: Player[] }>();

const playerId = ref<number>(0);
const data = ref<PlayerStats | null>(null);
const loading = ref(false);
const error = ref<string | null>(null);

watch(
	() => props.players,
	(players) => {
		if (!playerId.value && players.length) playerId.value = players[0]?.id ?? 0;
	},
	{ immediate: true },
);

watch(
	playerId,
	() => {
		if (playerId.value) load();
	},
	{ immediate: true },
);

async function load() {
	loading.value = true;
	error.value = null;
	try {
		data.value = await statsApi.getPlayerStats(playerId.value);
	} catch (err: any) {
		error.value = err.message || 'Failed to load player stats';
	} finally {
		loading.value = false;
	}
}
</script>

<template>
	<StatsCard title="Player Profile">
		<div class="filters">
			<select v-model.number="playerId">
				<option :value="0" disabled>Select player...</option>
				<option v-for="p in players" :key="p.id" :value="p.id">{{ p.name }}</option>
			</select>
		</div>

		<PlayerStatsDisplay :data="data" :loading="loading" :error="error" />
	</StatsCard>
</template>

<style scoped>
.filters {
	margin-bottom: 1rem;
}
</style>
