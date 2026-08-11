<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue';
import { matchesApi } from '../api/matches';
import { scoresApi, type CreateScorePayload } from '../api/scores';
import { squaresApi } from '../api/squares';
import type { Match, Player, Score, Square } from '../api/types';
import { EMPTY_TIME_MASK, useTimeMask } from '../composables/useTimeMask';
import Field from './Field.vue';
import SearchSelect, { type SearchOption } from './SearchSelect.vue';
import { formatClock, gameTypeLabel, parseClockStrict } from './stats/palette';

const props = defineProps<{ initial?: Score | null }>();

const emit = defineEmits<{
	(e: 'saved'): void;
	(e: 'saved-continue'): void;
	(e: 'cancel'): void;
}>();

const matches = ref<Match[]>([]);
const squares = ref<Square[]>([]);

const matchId = ref<number | null>(0);
const playerId = ref<number>(0);
const squareId = ref<number | null>(0);
const timestampInput = ref(EMPTY_TIME_MASK);

const matchParticipants = ref<Array<{ id: number; name: string }>>([]);

const error = ref<string | null>(null);
const loading = ref(false);

watch(
	() => props.initial,
	(sc) => {
		if (sc) {
			matchId.value = sc.match_id;
			playerId.value = sc.player.id;
			squareId.value = sc.square.id;
			timestampInput.value = sc.timestamp ? formatClock(sc.timestamp) : EMPTY_TIME_MASK;
		}
	},
	{ immediate: true },
);

watch(
	() => matchId.value,
	async (id) => {
		if (!id) {
			matchParticipants.value = [];
			if (!props.initial) playerId.value = 0;
			return;
		}
		const match = matches.value.find((m) => m.id === id);
		if (match) {
			matchParticipants.value = [
				{ id: match.player_one.id, name: match.player_one.name },
				{ id: match.player_two.id, name: match.player_two.name },
			];
			if (!props.initial && playerId.value && !matchParticipants.value.some((p) => p.id === playerId.value)) {
				playerId.value = 0;
			}
			return;
		}
		try {
			const detail = await matchesApi.getById(id);
			matchParticipants.value = [
				{ id: detail.player_one.id, name: detail.player_one.name },
				{ id: detail.player_two.id, name: detail.player_two.name },
			];
			if (!props.initial && playerId.value && !matchParticipants.value.some((p) => p.id === playerId.value)) {
				playerId.value = 0;
			}
		} catch {
			matchParticipants.value = [];
		}
	},
);

async function loadOptions() {
	try {
		const [allMatches, allSquares] = await Promise.all([
			matchesApi.listAll(),
			squaresApi.listAll(),
		]);
		matches.value = [...allMatches].sort(
			(a, b) => b.played_at.localeCompare(a.played_at) || b.id - a.id,
		);
		squares.value = allSquares;

		if (matchId.value) {
			const match = matches.value.find((m) => m.id === matchId.value);
			if (match) {
				matchParticipants.value = [
					{ id: match.player_one.id, name: match.player_one.name },
					{ id: match.player_two.id, name: match.player_two.name },
				];
			}
		}
	} catch (err: any) {
		error.value = err.message || 'Failed to load options';
	}
}

onMounted(loadOptions);

function matchLabel(m: Match): string {
	return `${m.player_one.name} vs ${m.player_two.name} (S${m.season.number}) — ${gameTypeLabel(m.game_type)}`;
}

const matchOptions = computed(() =>
	matches.value.map((m) => ({ id: m.id, label: matchLabel(m) })),
);

const selectedMatch = computed(() =>
	matches.value.find((m) => m.id === matchId.value),
);

const squareOptions = computed<SearchOption[]>(() =>
	squares.value
		.filter((s) => !selectedMatch.value || s.game_type === selectedMatch.value.game_type)
		.map((s) => ({
			id: s.id,
			label: s.name,
			badge: gameTypeLabel(s.game_type),
			badgeTone: s.game_type === 'dlc' ? 'dlc' : 'base',
		})),
);

const { onTimeInput } = useTimeMask(timestampInput);

async function save(): Promise<boolean> {
	error.value = null;

	if (!matchId.value) {
		error.value = 'Select a match';
		return false;
	}
	if (!playerId.value) {
		error.value = 'Select a player';
		return false;
	}
	if (!squareId.value) {
		error.value = 'Select a square';
		return false;
	}

	const timestamp = parseClockStrict(timestampInput.value);
	if (timestamp === null) {
		error.value = 'Timestamp must be HH:MM:SS (e.g. 01:02:54)';
		return false;
	}

	const payload: CreateScorePayload = {
		match_id: matchId.value,
		player_id: playerId.value,
		square_id: squareId.value,
		timestamp,
	};

	loading.value = true;
	try {
		if (props.initial) {
			await scoresApi.update(props.initial.id, payload);
		} else {
			await scoresApi.create(payload);
		}
		return true;
	} catch (err: any) {
		error.value = err.message || 'Failed to save score';
		return false;
	} finally {
		loading.value = false;
	}
}

async function submit() {
	if (await save()) emit('saved');
}

async function submitAndContinue() {
	if (!(await save())) return;
	playerId.value = 0;
	squareId.value = 0;
	timestampInput.value = EMPTY_TIME_MASK;
	emit('saved-continue');
}
</script>

<template>
	<form @submit.prevent="submit" style="margin: 0.75rem 0; padding: 0.75rem; border: 1px solid #ccc;">
		<h3>{{ initial ? 'Edit Score' : 'New Score' }}</h3>
		<Field label="Match" required>
			<SearchSelect v-model="matchId" :options="matchOptions" placeholder="Search match..." :disabled="loading" />
		</Field>
		<Field label="Player" required>
			<select v-model.number="playerId" :disabled="loading || !matchId" required>
				<option :value="0" disabled>{{ matchId ? 'Select player...' : 'Select a match first' }}</option>
				<option v-for="p in matchParticipants" :key="p.id" :value="p.id">{{ p.name }}</option>
			</select>
		</Field>
		<Field label="Square" required>
			<SearchSelect v-model="squareId" :options="squareOptions" placeholder="Search square..." :disabled="loading" />
		</Field>
		<Field label="Timestamp (HH:MM:SS since match start)" required>
			<input :value="timestampInput" type="text" placeholder="__:__:__" inputmode="numeric" :disabled="loading" @input="onTimeInput" />
		</Field>
		<p v-if="error" style="color: red;">{{ error }}</p>
		<div>
			<button type="submit" :disabled="loading">{{ loading ? 'Saving...' : 'Save' }}</button>
			<button v-if="!initial" type="button" :disabled="loading" @click="submitAndContinue">Save &amp; Add Another</button>
			<button type="button" :disabled="loading" @click="emit('cancel')">Cancel</button>
		</div>
	</form>
</template>
