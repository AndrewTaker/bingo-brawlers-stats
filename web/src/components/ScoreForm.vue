<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue';
import { matchesApi } from '../api/matches';
import { scoresApi, type CreateScorePayload } from '../api/scores';
import { squaresApi } from '../api/squares';
import type { Match, Player, Score, Square } from '../api/types';
import Field from './Field.vue';
import SearchSelect from './SearchSelect.vue';
import { formatClock, parseClockStrict } from './stats/palette';

const props = defineProps<{ initial?: Score | null }>();

const emit = defineEmits<{
	(e: 'saved'): void;
	(e: 'cancel'): void;
}>();

const matches = ref<Match[]>([]);
const squares = ref<Square[]>([]);

const matchId = ref<number | null>(0);
const playerId = ref<number>(0);
const squareId = ref<number | null>(0);
const timestampInput = ref('');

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
			timestampInput.value = sc.timestamp ? formatClock(sc.timestamp) : '';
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
	return `${m.player_one.name} vs ${m.player_two.name} (S${m.season.number})`;
}

const matchOptions = computed(() =>
	matches.value.map((m) => ({ id: m.id, label: matchLabel(m) })),
);

const squareOptions = computed(() =>
	squares.value.map((s) => ({
		id: s.id,
		label: s.game_type === 'dlc' ? `${s.name} (DLC)` : s.name,
	})),
);

async function submit() {
	error.value = null;

	if (!matchId.value) {
		error.value = 'Select a match';
		return;
	}
	if (!playerId.value) {
		error.value = 'Select a player';
		return;
	}
	if (!squareId.value) {
		error.value = 'Select a square';
		return;
	}

	const timestamp = timestampInput.value.trim() ? parseClockStrict(timestampInput.value) : 0;
	if (timestamp === null) {
		error.value = 'Timestamp must be HH:MM:SS (e.g. 01:02:54)';
		return;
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
		emit('saved');
	} catch (err: any) {
		error.value = err.message || 'Failed to save score';
	} finally {
		loading.value = false;
	}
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
			<input v-model="timestampInput" type="text" placeholder="01:02:54" pattern="\d{2}:\d{2}:\d{2}" maxlength="8" inputmode="numeric" required :disabled="loading" />
		</Field>
		<p v-if="error" style="color: red;">{{ error }}</p>
		<div>
			<button type="submit" :disabled="loading">{{ loading ? 'Saving...' : 'Save' }}</button>
			<button type="button" :disabled="loading" @click="emit('cancel')">Cancel</button>
		</div>
	</form>
</template>
