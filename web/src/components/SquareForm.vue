<script setup lang="ts">
import { ref, watch } from 'vue';
import { squaresApi, type CreateSquarePayload } from '../api/squares';
import type { Square } from '../api/types';
import Field from './Field.vue';

const props = defineProps<{ initial?: Square | null }>();

const emit = defineEmits<{
	(e: 'saved'): void;
	(e: 'cancel'): void;
}>();

const name = ref('');
const gameType = ref<'base_game' | 'dlc'>('base_game');
const error = ref<string | null>(null);
const loading = ref(false);

watch(
	() => props.initial,
	(s) => {
		name.value = s?.name ?? '';
		gameType.value = s?.game_type ?? 'base_game';
	},
	{ immediate: true },
);

async function submit() {
	error.value = null;

	const payload: CreateSquarePayload = {
		name: name.value.trim(),
		game_type: gameType.value,
	};

	loading.value = true;
	try {
		if (props.initial) {
			await squaresApi.update(props.initial.id, payload);
		} else {
			await squaresApi.create(payload);
		}
		emit('saved');
	} catch (err: any) {
		error.value = err.message || 'Failed to save square';
	} finally {
		loading.value = false;
	}
}
</script>

<template>
	<form @submit.prevent="submit" style="margin: 0.75rem 0; padding: 0.75rem; border: 1px solid #ccc;">
		<h3>{{ initial ? 'Edit Square' : 'New Square' }}</h3>
		<Field label="Name" required>
			<input v-model="name" type="text" required :disabled="loading" />
		</Field>
		<Field label="Game Type" required>
			<select v-model="gameType" :disabled="loading">
				<option value="base_game">Base Game</option>
				<option value="dlc">DLC</option>
			</select>
		</Field>
		<p v-if="error" style="color: red;">{{ error }}</p>
		<div>
			<button type="submit" :disabled="loading">{{ loading ? 'Saving...' : 'Save' }}</button>
			<button type="button" :disabled="loading" @click="emit('cancel')">Cancel</button>
		</div>
	</form>
</template>
