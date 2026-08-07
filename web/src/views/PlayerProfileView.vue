<script setup lang="ts">
import { onMounted, ref, watch } from 'vue';
import { RouterLink, useRoute } from 'vue-router';
import { statsApi, type PlayerStats, type SeasonRef } from '../api/stats';
import PlayerStatsDisplay from '../components/stats/PlayerStatsDisplay.vue';

const route = useRoute();
const playerId = Number(route.params.id);

const seasons = ref<SeasonRef[]>([]);
const seasonId = ref(0);
const data = ref<PlayerStats | null>(null);
const loading = ref(false);
const error = ref<string | null>(null);

async function load() {
	loading.value = true;
	error.value = null;
	try {
		data.value = await statsApi.getPlayerStats(playerId, seasonId.value || undefined);
	} catch (err: any) {
		error.value = err.message || 'Failed to load player stats';
	} finally {
		loading.value = false;
	}
}

watch(seasonId, load);

onMounted(async () => {
	try {
		const res = await statsApi.getSeasons();
		seasons.value = res.data.map((s) => s.season);
		seasonId.value = seasons.value.length
			? Math.max(...seasons.value.map((s) => s.id))
			: 0;
	} catch (err: any) {
		error.value = err.message || 'Failed to load seasons';
		await load();
		return;
	}
	if (!seasonId.value) await load();
});
</script>

<template>
	<div>
		<h1>{{ data?.player.name ?? 'Player Profile' }}</h1>
		<p>
			<RouterLink to="/players">&larr; Back to players</RouterLink>
		</p>

		<div style="margin: 0.75rem 0;">
			<label>Season
				<select v-model.number="seasonId" :disabled="loading">
					<option :value="0">All Seasons</option>
					<option v-for="s in seasons" :key="s.id" :value="s.id">
						Season {{ s.number }}
					</option>
				</select>
			</label>
		</div>

		<PlayerStatsDisplay :data="data" :loading="loading" :error="error" />
	</div>
</template>
