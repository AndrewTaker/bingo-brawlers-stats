<script setup lang="ts">
import { computed, onMounted, ref } from 'vue';
import { playersApi } from '../api/players';
import { statsApi, type Overview, type SeasonRef, type SeasonStats } from '../api/stats';
import type { Player } from '../api/types';
import DoughnutCard from '../components/stats/DoughnutCard.vue';
import HeadToHeadPanel from '../components/stats/HeadToHeadPanel.vue';
import LeaderboardPanel from '../components/stats/LeaderboardPanel.vue';
import OverviewCards from '../components/stats/OverviewCards.vue';
import { conditionLabel, gameTypeLabel, palette } from '../components/stats/palette';
import PlayerProfilePanel from '../components/stats/PlayerProfilePanel.vue';
import SeasonPanel from '../components/stats/SeasonPanel.vue';
import SquareStatsPanel from '../components/stats/SquareStatsPanel.vue';

const overview = ref<Overview | null>(null);
const seasons = ref<SeasonStats[]>([]);
const players = ref<Player[]>([]);
const error = ref<string | null>(null);

const seasonRefs = computed<SeasonRef[]>(() => seasons.value.map((s) => s.season));

function entriesFor(map: Record<string, number> | undefined) {
	const items = Object.entries(map ?? {}).map(([key, value]) => ({ key, value: value ?? 0 }));
	items.sort((a, b) => b.value - a.value);
	return items;
}

const conditionItems = computed(() => entriesFor(overview.value?.matches_by_condition));
const gameTypeItems = computed(() => entriesFor(overview.value?.matches_by_game_type));

const conditionChart = computed(() => ({
	labels: conditionItems.value.map((i) => conditionLabel(i.key)),
	values: conditionItems.value.map((i) => i.value),
	colors: conditionItems.value.map((i) =>
		i.key === 'line' ? palette.line : i.key === 'majority' ? palette.majority : palette.unknown,
	),
}));

const gameTypeChart = computed(() => ({
	labels: gameTypeItems.value.map((i) => gameTypeLabel(i.key)),
	values: gameTypeItems.value.map((i) => i.value),
	colors: gameTypeItems.value.map((i) =>
		i.key === 'base_game'
			? palette.baseGame
			: i.key === 'dlc'
				? palette.dlc
				: i.key === 'mixed'
					? palette.mixed
					: palette.unknown,
	),
}));

onMounted(async () => {
	try {
		const [ov, ss, pl] = await Promise.all([
			statsApi.getOverview(),
			statsApi.getSeasons(),
			playersApi.getAll(1, 100),
		]);
		overview.value = ov;
		seasons.value = ss.data;
		players.value = pl.data;
	} catch (err: any) {
		error.value = err.message || 'Failed to load stats dashboard';
	}
});
</script>

<template>
	<div class="stats-page">
		<h1>Stats Dashboard</h1>
		<p class="sub">Elden Ring Bingo Brawlers — across all seasons.</p>

		<p v-if="error" class="error">{{ error }}</p>

		<template v-else>
			<OverviewCards v-if="overview" :overview="overview" />

			<div v-if="overview" class="chart-row">
				<DoughnutCard
					title="Matches by Win Condition"
					:labels="conditionChart.labels"
					:values="conditionChart.values"
					:colors="conditionChart.colors"
				/>
				<DoughnutCard
					title="Matches by Game Type"
					:labels="gameTypeChart.labels"
					:values="gameTypeChart.values"
					:colors="gameTypeChart.colors"
				/>
			</div>

			<div class="section-grid">
				<LeaderboardPanel :seasons="seasonRefs" />
				<SeasonPanel :seasons="seasons" />
			</div>

			<div class="square-panel">
				<SquareStatsPanel />
			</div>

			<div class="section-grid">
				<HeadToHeadPanel :players="players" />
				<PlayerProfilePanel :players="players" />
			</div>
		</template>
	</div>
</template>

<style scoped>
.stats-page {
	padding: 1rem 1.25rem;
	max-width: 1280px;
	margin: 0 auto;
}
h1 {
	margin: 0;
	font-size: 1.5rem;
	font-weight: 700;
	color: #111827;
}
.sub {
	margin: 0.15rem 0 1rem;
	color: #6b7280;
	font-size: 0.9rem;
}
.error {
	color: #b91c1c;
}
.chart-row {
	display: grid;
	grid-template-columns: repeat(auto-fit, minmax(280px, 1fr));
	gap: 1rem;
	margin-top: 1rem;
}
.section-grid {
	display: grid;
	grid-template-columns: repeat(auto-fit, minmax(340px, 1fr));
	gap: 1rem;
	margin-top: 1rem;
	align-items: start;
}
.square-panel {
	margin-top: 1rem;
}
</style>
