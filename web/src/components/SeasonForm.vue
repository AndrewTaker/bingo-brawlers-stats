<script setup lang="ts">
import { ref, watch } from 'vue';
import { seasonsApi } from '../api/seasons';
import type { Season } from '../api/types';
import Field from './Field.vue';

const props = defineProps<{ initial?: Season | null }>();

const emit = defineEmits<{
	(e: 'saved'): void;
	(e: 'cancel'): void;
}>();

const number = ref<number>(0);
const error = ref<string | null>(null);
const loading = ref(false);

watch(
	() => props.initial,
	(s) => {
		number.value = s?.number ?? 0;
	},
	{ immediate: true },
);

async function submit() {
	error.value = null;
	loading.value = true;
	try {
		if (props.initial) {
			await seasonsApi.update(props.initial.id, { number: number.value });
		} else {
			await seasonsApi.create({ number: number.value });
		}
		emit('saved');
	} catch (err: any) {
		error.value = err.message || 'Failed to save season';
	} finally {
		loading.value = false;
	}
}
</script>

<template>
	<form @submit.prevent="submit" style="margin: 0.75rem 0; padding: 0.75rem; border: 1px solid #ccc;">
		<h3>{{ initial ? 'Edit Season' : 'New Season' }}</h3>
		<Field label="Number" required>
			<input v-model.number="number" type="number" min="1" required :disabled="loading" />
		</Field>
		<p v-if="error" style="color: red;">{{ error }}</p>
		<div>
			<button type="submit" :disabled="loading">{{ loading ? 'Saving...' : 'Save' }}</button>
			<button type="button" :disabled="loading" @click="emit('cancel')">Cancel</button>
		</div>
	</form>
</template>
