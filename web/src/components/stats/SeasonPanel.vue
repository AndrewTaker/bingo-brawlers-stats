<script setup lang="ts">
import type { SeasonStats } from '../../api/stats';
import Spoiler from '../Spoiler.vue';
import StatsCard from './StatsCard.vue';

defineProps<{ seasons: SeasonStats[] }>();
</script>

<template>
	<StatsCard title="Season Champions">
		<div v-if="!seasons.length" class="state">No season data yet.</div>
		<div v-else class="grid">
			<div v-for="s in seasons" :key="s.season.id" class="season">
				<div class="head">
					<span class="name">Season {{ s.season.number }}</span>
					<span class="meta">{{ s.total_matches }} matches · {{ s.players_count }} players</span>
				</div>
				<Spoiler block>
					<div v-if="s.champion" class="podium first">
						<span class="medal">1</span>
						<span class="p-name"><RouterLink :to="`/players/${s.champion.id}`">{{ s.champion.name }}</RouterLink></span>
						<span class="wins">{{ s.champion.wins }}W</span>
					</div>
				</Spoiler>
				<Spoiler block>
					<div v-if="s.runner_up" class="podium">
						<span class="medal">2</span>
						<span class="p-name"><RouterLink :to="`/players/${s.runner_up.id}`">{{ s.runner_up.name }}</RouterLink></span>
						<span class="wins">{{ s.runner_up.wins }}W</span>
					</div>
				</Spoiler>
				<div v-if="!s.champion" class="state">No matches</div>
			</div>
		</div>
	</StatsCard>
</template>

<style scoped>
.state {
	color: #6b7280;
	font-size: 0.875rem;
	margin: 0.5rem 0;
}
.grid {
	display: grid;
	grid-template-columns: repeat(auto-fit, minmax(180px, 1fr));
	gap: 0.75rem;
}
.season {
	border: 1px solid #e5e7eb;
	border-radius: 10px;
	padding: 0.7rem 0.85rem;
}
.head {
	margin-bottom: 0.5rem;
}
.name {
	font-weight: 700;
	color: #111827;
	display: block;
}
.meta {
	font-size: 0.72rem;
	color: #9ca3af;
}
.podium {
	display: flex;
	align-items: center;
	gap: 0.45rem;
	font-size: 0.85rem;
	padding: 0.25rem 0;
}
.medal {
	display: inline-flex;
	align-items: center;
	justify-content: center;
	width: 1.15rem;
	height: 1.15rem;
	border-radius: 50%;
	background: #eef2ff;
	color: #3730a3;
	font-size: 0.65rem;
	font-weight: 700;
	flex: none;
}
.podium.first .medal {
	background: #fffbeb;
	color: #92400e;
}
.p-name {
	font-weight: 600;
	color: #374151;
	flex: 1;
	white-space: nowrap;
	overflow: hidden;
	text-overflow: ellipsis;
}
.wins {
	font-size: 0.75rem;
	color: #6b7280;
}
</style>
