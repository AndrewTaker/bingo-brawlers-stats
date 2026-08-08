<script setup lang="ts">
import { onMounted, ref } from 'vue';
import { scoresApi } from '../api/scores';
import type { Score } from '../api/types';
import ScoreForm from '../components/ScoreForm.vue';
import Pagination from '../components/Pagination.vue';
import FlashMessage from '../components/FlashMessage.vue';
import { useFlash } from '../composables/useFlash';
import { useTableSearch } from '../composables/useTableSearch';
import { isAuthed } from '../auth';
import { formatClock } from '../components/stats/palette';

const scores = ref<Score[]>([]);
const page = ref(1);
const totalPages = ref(1);
const loading = ref(false);
const error = ref<string | null>(null);
const { flash, flashMessage } = useFlash();

const { query, results, loading: searchLoading, error: searchError, total, searching, tableItems, tableLoading } = useTableSearch<Score>(
	scores,
	loading,
	() => scoresApi.listAll(),
	(sc, q) => `${sc.player.name} ${sc.square.name}`.toLowerCase().includes(q),
);

const showForm = ref(false);
const editing = ref<Score | null>(null);

async function load() {
	loading.value = true;
	error.value = null;
	try {
		const res = await scoresApi.getAll(page.value);
		scores.value = res.data;
		totalPages.value = res.total_pages;
		if (page.value > res.total_pages && res.total_pages > 0) {
			page.value = res.total_pages;
			await load();
			return;
		}
	} catch (err: any) {
		error.value = err.message || 'Failed to load scores';
		flashMessage('error', err.message || 'Failed to load scores');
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

function openEdit(score: Score) {
	editing.value = score;
	showForm.value = true;
}

function closeForm() {
	showForm.value = false;
	editing.value = null;
}

async function onSaved() {
	const wasEditing = !!editing.value;
	closeForm();
	flashMessage('success', wasEditing ? 'Score saved' : 'Score created');
	await load();
}

async function onSavedContinue() {
	flashMessage('success', 'Score created');
	await load();
}

async function handleDelete(score: Score) {
	if (!confirm(`Delete score "${score.player.name}" → "${score.square.name}"?`)) return;
	try {
		await scoresApi.delete(score.id);
		flashMessage('success', 'Score deleted');
		await load();
	} catch (err: any) {
		flashMessage('error', err.message || 'Failed to delete score');
	}
}

onMounted(load);
</script>

<template>
	<div>
		<h1>Scores</h1>
		<button v-if="isAuthed()" @click="openCreate">+ New Score</button>

		<FlashMessage :flash="flash" />

		<ScoreForm
			v-if="showForm"
			:initial="editing"
			@saved="onSaved"
			@saved-continue="onSavedContinue"
			@cancel="closeForm"
		/>

		<input v-model="query" type="search" placeholder="Search scores (player, square)..." style="margin: 0.75rem 0; padding: 0.25rem 0.5rem;" />

		<p v-if="searching && searchLoading && !tableItems.length">Searching scores...</p>
		<p v-else-if="searching && searchError && !tableItems.length" style="color: red;">{{ searchError }}</p>
		<p v-else-if="searching && !searchLoading && !searchError && !tableItems.length">No scores match "{{ query.trim() }}".</p>
		<p v-else-if="!searching && loading && !scores.length">Loading scores...</p>
		<p v-else-if="!searching && error && !scores.length" style="color: red;">{{ error }}</p>
		<p v-else-if="!searching && !loading && !error && !scores.length">No scores found.</p>

		<p v-if="searching && results.length" style="color: #6b7280; margin: 0.5rem 0;">{{ results.length }} of {{ total }} results</p>
		<p v-else-if="!searching && loading && scores.length" style="color: #6b7280; margin: 0.5rem 0;">Loading...</p>
		<p v-if="searching && searchLoading && results.length" style="color: #6b7280; margin: 0.5rem 0;">Searching...</p>

		<table v-if="tableItems.length" :class="{ 'is-loading': tableLoading }" style="border-collapse: collapse; margin: 0.75rem 0;">
			<thead>
				<tr>
					<th style="text-align: left; padding: 0.25rem 0.75rem 0.25rem 0;">ID</th>
					<th style="text-align: left; padding: 0.25rem 0.75rem 0.25rem 0;">Match ID</th>
					<th style="text-align: left; padding: 0.25rem 0.75rem 0.25rem 0;">Player</th>
					<th style="text-align: left; padding: 0.25rem 0.75rem 0.25rem 0;">Square</th>
					<th style="text-align: left; padding: 0.25rem 0.75rem 0.25rem 0;">Timestamp</th>
					<th v-if="isAuthed()"></th>
				</tr>
			</thead>
			<tbody>
				<tr v-for="score in tableItems" :key="score.id">
					<td style="padding: 0.25rem 0.75rem 0.25rem 0;">{{ score.id }}</td>
					<td style="padding: 0.25rem 0.75rem 0.25rem 0;">{{ score.match_id }}</td>
					<td style="padding: 0.25rem 0.75rem 0.25rem 0;">{{ score.player.name }}</td>
					<td style="padding: 0.25rem 0.75rem 0.25rem 0;">{{ score.square.name }}</td>
					<td style="padding: 0.25rem 0.75rem 0.25rem 0;">{{ formatClock(score.timestamp) }}</td>
					<td v-if="isAuthed()" style="padding: 0.25rem 0;">
						<button @click="openEdit(score)">Edit</button>
						<button @click="handleDelete(score)">Delete</button>
					</td>
				</tr>
			</tbody>
		</table>

		<Pagination v-if="!searching" :page="page" :total-pages="totalPages" :disabled="loading" @change="onPageChange" />
	</div>
</template>

<style scoped>
.is-loading {
	opacity: 0.55;
	transition: opacity 0.15s;
}
</style>
