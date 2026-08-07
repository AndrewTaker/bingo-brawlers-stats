<script setup lang="ts">
import { onMounted, ref } from 'vue';
import { seasonsApi } from '../api/seasons';
import type { Season } from '../api/types';
import SeasonForm from '../components/SeasonForm.vue';
import Pagination from '../components/Pagination.vue';
import FlashMessage from '../components/FlashMessage.vue';
import { useFlash } from '../composables/useFlash';
import { isAuthed } from '../auth';

const seasons = ref<Season[]>([]);
const page = ref(1);
const totalPages = ref(1);
const loading = ref(false);
const error = ref<string | null>(null);
const { flash, flashMessage } = useFlash();

const showForm = ref(false);
const editing = ref<Season | null>(null);

async function load() {
	loading.value = true;
	error.value = null;
	try {
		const res = await seasonsApi.getAll(page.value);
		seasons.value = res.data;
		totalPages.value = res.total_pages;
		if (page.value > res.total_pages && res.total_pages > 0) {
			page.value = res.total_pages;
			await load();
			return;
		}
	} catch (err: any) {
		error.value = err.message || 'Failed to load seasons';
		flashMessage('error', err.message || 'Failed to load seasons');
	} finally {
		loading.value = false;
	}
}

function onPageChange(p: number) {
	page.value = p;
	load();
}

function openCreate() {
	editing.value = null;
	showForm.value = true;
}

function openEdit(season: Season) {
	editing.value = season;
	showForm.value = true;
}

function closeForm() {
	showForm.value = false;
	editing.value = null;
}

async function onSaved() {
	const wasEditing = !!editing.value;
	closeForm();
	flashMessage('success', wasEditing ? 'Season saved' : 'Season created');
	await load();
}

async function handleDelete(season: Season) {
	if (!confirm(`Delete season ${season.number}?`)) return;
	try {
		await seasonsApi.delete(season.id);
		flashMessage('success', 'Season deleted');
		await load();
	} catch (err: any) {
		flashMessage('error', err.message || 'Failed to delete season');
	}
}

onMounted(load);
</script>

<template>
	<div>
		<h1>Seasons</h1>
		<button v-if="isAuthed()" @click="openCreate">+ New Season</button>

		<FlashMessage :flash="flash" />

		<SeasonForm
			v-if="showForm"
			:initial="editing"
			@saved="onSaved"
			@cancel="closeForm"
		/>

		<p v-if="loading && !seasons.length">Loading seasons...</p>
		<p v-else-if="error && !seasons.length" style="color: red;">{{ error }}</p>
		<p v-else-if="!loading && !error && !seasons.length">No seasons found.</p>

		<p v-if="loading && seasons.length" style="color: #6b7280; margin: 0.5rem 0;">Loading...</p>

		<table v-if="seasons.length" :class="{ 'is-loading': loading }" style="border-collapse: collapse; margin: 0.75rem 0;">
			<thead>
				<tr>
					<th style="text-align: left; padding: 0.25rem 0.75rem 0.25rem 0;">ID</th>
					<th style="text-align: left; padding: 0.25rem 0.75rem 0.25rem 0;">Number</th>
					<th v-if="isAuthed()"></th>
				</tr>
			</thead>
			<tbody>
				<tr v-for="season in seasons" :key="season.id">
					<td style="padding: 0.25rem 0.75rem 0.25rem 0;">{{ season.id }}</td>
					<td style="padding: 0.25rem 0.75rem 0.25rem 0;">{{ season.number }}</td>
					<td v-if="isAuthed()" style="padding: 0.25rem 0;">
						<button @click="openEdit(season)">Edit</button>
						<button @click="handleDelete(season)">Delete</button>
					</td>
				</tr>
			</tbody>
		</table>

		<Pagination :page="page" :total-pages="totalPages" :disabled="loading" @change="onPageChange" />
	</div>
</template>

<style scoped>
.is-loading {
	opacity: 0.55;
	transition: opacity 0.15s;
}
</style>
