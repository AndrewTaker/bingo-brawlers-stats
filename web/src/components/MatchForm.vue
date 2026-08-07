<script setup lang="ts">
import { onMounted, ref, watch } from 'vue';
import { matchesApi, type CreateMatchPayload } from '../api/matches';
import { playersApi } from '../api/players';
import { seasonsApi } from '../api/seasons';
import type { Match, Player, Season } from '../api/types';
import Field from './Field.vue';
import { formatClock, parseClock } from './stats/palette';

const props = defineProps<{ initial?: Match | null }>();

const emit = defineEmits<{
	(e: 'saved'): void;
	(e: 'cancel'): void;
}>();

const seasons = ref<Season[]>([]);
const players = ref<Player[]>([]);

const seasonId = ref<number>(0);
const playerOneId = ref<number>(0);
const playerTwoId = ref<number>(0);
const winnerId = ref<number>(0);
const winCondition = ref<'line' | 'majority'>('line');
const durationInput = ref('');
const playedAt = ref('');

const error = ref<string | null>(null);
const loading = ref(false);

watch(
	() => props.initial,
	(m) => {
		if (m) {
			seasonId.value = m.season.id;
			playerOneId.value = m.player_one.id;
			playerTwoId.value = m.player_two.id;
			winnerId.value = m.winner?.id ?? 0;
			winCondition.value = m.win_condition;
			durationInput.value = m.duration ? formatClock(m.duration) : '';
			playedAt.value = m.played_at;
		}
	},
	{ immediate: true },
);

watch(
	() => [playerOneId.value, playerTwoId.value],
	() => {
		if (winnerId.value && winnerId.value !== playerOneId.value && winnerId.value !== playerTwoId.value) {
			winnerId.value = 0;
		}
	},
);

async function loadOptions() {
	try {
		const [seasonsRes, playersRes] = await Promise.all([
			seasonsApi.getAll(1, 100),
			playersApi.getAll(1, 100),
		]);
		seasons.value = seasonsRes.data;
		players.value = playersRes.data;
	} catch (err: any) {
		error.value = err.message || 'Failed to load options';
	}
}

onMounted(loadOptions);

async function submit() {
	error.value = null;

	const duration = durationInput.value.trim() ? parseClock(durationInput.value) : 0;
	if (duration === null) {
		error.value = 'Duration must be a valid time like 01:02:54';
		return;
	}

	const payload: CreateMatchPayload = {
		player_one_id: playerOneId.value,
		player_two_id: playerTwoId.value,
		winner_id: winnerId.value ? winnerId.value : null,
		season_id: seasonId.value,
		played_at: playedAt.value.trim() || null,
		win_condition: winCondition.value,
		duration,
	};

	loading.value = true;
	try {
		if (props.initial) {
			await matchesApi.update(props.initial.id, payload);
		} else {
			await matchesApi.create(payload);
		}
		emit('saved');
	} catch (err: any) {
		error.value = err.message || 'Failed to save match';
	} finally {
		loading.value = false;
	}
}
</script>

<template>
	<form @submit.prevent="submit" style="margin: 0.75rem 0; padding: 0.75rem; border: 1px solid #ccc;">
		<h3>{{ initial ? 'Edit Match' : 'New Match' }}</h3>
		<Field label="Season" required>
			<select v-model.number="seasonId" :disabled="loading" required>
				<option :value="0" disabled>Select season...</option>
				<option v-for="s in seasons" :key="s.id" :value="s.id">Season {{ s.number }}</option>
			</select>
		</Field>
		<Field label="Player One" required>
			<select v-model.number="playerOneId" :disabled="loading" required>
				<option :value="0" disabled>Select player...</option>
				<option v-for="p in players" :key="p.id" :value="p.id" :disabled="p.id === playerTwoId">{{ p.name }}</option>
			</select>
		</Field>
		<Field label="Player Two" required>
			<select v-model.number="playerTwoId" :disabled="loading" required>
				<option :value="0" disabled>Select player...</option>
				<option v-for="p in players" :key="p.id" :value="p.id" :disabled="p.id === playerOneId">{{ p.name }}</option>
			</select>
		</Field>
		<Field label="Winner">
			<select v-model.number="winnerId" :disabled="loading">
				<option :value="0">— none —</option>
				<option v-if="playerOneId" :value="playerOneId">{{ players.find((p) => p.id === playerOneId)?.name }}</option>
				<option v-if="playerTwoId" :value="playerTwoId">{{ players.find((p) => p.id === playerTwoId)?.name }}</option>
			</select>
		</Field>
		<Field label="Win Condition" required>
			<select v-model="winCondition" :disabled="loading">
				<option value="line">Line</option>
				<option value="majority">Majority</option>
			</select>
		</Field>
		<Field label="Duration (HH:MM:SS)">
			<input v-model="durationInput" type="text" placeholder="01:02:54" :disabled="loading" />
		</Field>
		<Field label="Played At (YYYY-MM-DD HH:MM:SS)">
			<input v-model="playedAt" type="text" placeholder="2026-01-10 18:00:00" :disabled="loading" />
		</Field>
		<p v-if="error" style="color: red;">{{ error }}</p>
		<div>
			<button type="submit" :disabled="loading">{{ loading ? 'Saving...' : 'Save' }}</button>
			<button type="button" :disabled="loading" @click="emit('cancel')">Cancel</button>
		</div>
	</form>
</template>
