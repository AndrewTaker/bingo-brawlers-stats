<script setup lang="ts">
import { ref, watch } from 'vue';
import { playersApi, type CreatePlayerPayload, type UpdatePlayerPayload } from '../api/players';
import type { Player } from '../api/types';
import Field from './Field.vue';

const props = defineProps<{ initial?: Player | null }>();

const emit = defineEmits<{
	(e: 'saved'): void;
	(e: 'cancel'): void;
}>();

const name = ref('');
const twitchUrl = ref('');
const country = ref('');
const error = ref<string | null>(null);
const loading = ref(false);

watch(
	() => props.initial,
	(p) => {
		name.value = p?.name ?? '';
		twitchUrl.value = p?.twitch_url ?? '';
		country.value = p?.country ?? '';
	},
	{ immediate: true },
);

async function submit() {
	error.value = null;

	const payload: CreatePlayerPayload = {
		name: name.value.trim(),
		twitch_url: twitchUrl.value.trim() || null,
		country: country.value.trim() || null,
	};

	loading.value = true;
	try {
		if (props.initial) {
			await playersApi.update(props.initial.id, payload as UpdatePlayerPayload);
		} else {
			await playersApi.create(payload);
		}
		emit('saved');
	} catch (err: any) {
		error.value = err.message || 'Failed to save player';
	} finally {
		loading.value = false;
	}
}
</script>

<template>
	<form @submit.prevent="submit" style="margin: 0.75rem 0; padding: 0.75rem; border: 1px solid #ccc;">
		<h3>{{ initial ? 'Edit Player' : 'New Player' }}</h3>
		<Field label="Name" required>
			<input v-model="name" type="text" required :disabled="loading" />
		</Field>
		<Field label="Twitch URL">
			<input v-model="twitchUrl" type="url" placeholder="https://twitch.tv/..." :disabled="loading" />
		</Field>
		<Field label="Country">
			<input v-model="country" type="text" maxlength="2" placeholder="e.g. US" :disabled="loading" />
		</Field>
		<p v-if="error" style="color: red;">{{ error }}</p>
		<div>
			<button type="submit" :disabled="loading">{{ loading ? 'Saving...' : 'Save' }}</button>
			<button type="button" :disabled="loading" @click="emit('cancel')">Cancel</button>
		</div>
	</form>
</template>
