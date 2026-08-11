<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue';
import { matchesApi, type CreateMatchPayload } from '../api/matches';
import { playersApi } from '../api/players';
import { seasonsApi } from '../api/seasons';
import type { Match, Player, Season } from '../api/types';
import { EMPTY_TIME_MASK, useTimeMask } from '../composables/useTimeMask';
import Field from './Field.vue';
import SearchSelect from './SearchSelect.vue';
import { formatClock, parseClockStrict } from './stats/palette';

const props = defineProps<{ initial?: Match | null }>();

const emit = defineEmits<{
	(e: 'saved'): void;
	(e: 'cancel'): void;
}>();

const seasons = ref<Season[]>([]);
const players = ref<Player[]>([]);

const seasonId = ref<number>(0);
const playerOneId = ref<number | null>(0);
const playerTwoId = ref<number | null>(0);
const winnerId = ref<number>(0);
const winCondition = ref<'line' | 'majority'>('line');
const gameType = ref<'base_game' | 'dlc'>('base_game');
const durationInput = ref(EMPTY_TIME_MASK);
const playedAt = ref('');

const { onTimeInput } = useTimeMask(durationInput);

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
			gameType.value = m.game_type;
			durationInput.value = m.duration ? formatClock(m.duration) : EMPTY_TIME_MASK;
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
		const [seasonsRes, allPlayers] = await Promise.all([
			seasonsApi.getAll(1, 100),
			playersApi.listAll(),
		]);
		seasons.value = seasonsRes.data;
		players.value = allPlayers;
	} catch (err: any) {
		error.value = err.message || 'Failed to load options';
	}
}

onMounted(loadOptions);

const playerOptions = computed(() =>
	players.value.map((p) => ({ id: p.id, label: p.name })),
);
const playerOneOptions = computed(() =>
	playerOptions.value.filter((o) => o.id !== playerTwoId.value),
);
const playerTwoOptions = computed(() =>
	playerOptions.value.filter((o) => o.id !== playerOneId.value),
);

async function submit() {
	error.value = null;

	if (!seasonId.value) {
		error.value = 'Select a season';
		return;
	}
	if (!playerOneId.value) {
		error.value = 'Select player one';
		return;
	}
	if (!playerTwoId.value) {
		error.value = 'Select player two';
		return;
	}
	if (playerOneId.value === playerTwoId.value) {
		error.value = 'Player one and player two must be different';
		return;
	}

	const duration = durationInput.value === EMPTY_TIME_MASK ? 0 : parseClockStrict(durationInput.value);
	if (duration === null) {
		error.value = 'Duration must be HH:MM:SS (e.g. 01:02:54)';
		return;
	}

	const payload: CreateMatchPayload = {
		player_one_id: playerOneId.value,
		player_two_id: playerTwoId.value,
		winner_id: winnerId.value ? winnerId.value : null,
		season_id: seasonId.value,
		played_at: playedAt.value.trim() || null,
		win_condition: winCondition.value,
		game_type: gameType.value,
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
			<SearchSelect v-model="playerOneId" :options="playerOneOptions" placeholder="Search player..." :disabled="loading" />
		</Field>
		<Field label="Player Two" required>
			<SearchSelect v-model="playerTwoId" :options="playerTwoOptions" placeholder="Search player..." :disabled="loading" />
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
		<Field label="Game Type" required>
			<select v-model="gameType" :disabled="loading">
				<option value="base_game">Base Game</option>
				<option value="dlc">DLC</option>
			</select>
		</Field>
		<Field label="Duration (HH:MM:SS)">
			<input :value="durationInput" type="text" placeholder="__:__:__" inputmode="numeric" :disabled="loading" @input="onTimeInput" />
		</Field>
		<Field label="Played At (YYYY-MM-DD)">
			<input v-model="playedAt" type="date" :disabled="loading" />
		</Field>
		<p v-if="error" style="color: red;">{{ error }}</p>
		<div>
			<button type="submit" :disabled="loading">{{ loading ? 'Saving...' : 'Save' }}</button>
			<button type="button" :disabled="loading" @click="emit('cancel')">Cancel</button>
		</div>
	</form>
</template>
