<script setup lang="ts">
import { onMounted, ref, watch } from 'vue';
import { matchesApi } from '../api/matches';
import { scoresApi, type CreateScorePayload } from '../api/scores';
import { squaresApi } from '../api/squares';
import type { Match, Player, Score, Square } from '../api/types';
import Field from './Field.vue';

const props = defineProps<{ initial?: Score | null }>();

const emit = defineEmits<{
	(e: 'saved'): void;
	(e: 'cancel'): void;
}>();

const matches = ref<Match[]>([]);
const squares = ref<Square[]>([]);

const matchId = ref<number>(0);
const playerId = ref<number>(0);
const squareId = ref<number>(0);
const timestamp = ref<number>(0);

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
			timestamp.value = sc.timestamp;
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
		const [matchesRes, squaresRes] = await Promise.all([
			matchesApi.getAll(1, 100),
			squaresApi.getAll(1, 100),
		]);
		matches.value = matchesRes.data;
		squares.value = squaresRes.data;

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

async function submit() {
	error.value = null;

	const payload: CreateScorePayload = {
		match_id: matchId.value,
		player_id: playerId.value,
		square_id: squareId.value,
		timestamp: timestamp.value || 0,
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
			<select v-model.number="matchId" :disabled="loading" required>
				<option :value="0" disabled>Select match...</option>
				<option v-for="m in matches" :key="m.id" :value="m.id">{{ matchLabel(m) }}</option>
			</select>
		</Field>
		<Field label="Player" required>
			<select v-model.number="playerId" :disabled="loading || !matchId" required>
				<option :value="0" disabled>{{ matchId ? 'Select player...' : 'Select a match first' }}</option>
				<option v-for="p in matchParticipants" :key="p.id" :value="p.id">{{ p.name }}</option>
			</select>
		</Field>
		<Field label="Square" required>
			<select v-model.number="squareId" :disabled="loading" required>
				<option :value="0" disabled>Select square...</option>
				<option v-for="s in squares" :key="s.id" :value="s.id">{{ s.name }}</option>
			</select>
		</Field>
		<Field label="Timestamp (seconds since match start)" required>
			<input v-model.number="timestamp" type="number" min="0" required :disabled="loading" />
		</Field>
		<p v-if="error" style="color: red;">{{ error }}</p>
		<div>
			<button type="submit" :disabled="loading">{{ loading ? 'Saving...' : 'Save' }}</button>
			<button type="button" :disabled="loading" @click="emit('cancel')">Cancel</button>
		</div>
	</form>
</template>
