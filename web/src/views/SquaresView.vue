<script setup lang="ts">
import { onMounted, ref } from 'vue';
import { squaresApi } from '../api/squares';
import type { Square } from '../api/types';
import SquareForm from '../components/SquareForm.vue';
import Pagination from '../components/Pagination.vue';
import FlashMessage from '../components/FlashMessage.vue';
import { useFlash } from '../composables/useFlash';
import { useTableSearch } from '../composables/useTableSearch';
import { isAuthed } from '../auth';

const squares = ref<Square[]>([]);
const page = ref(1);
const totalPages = ref(1);
const loading = ref(false);
const error = ref<string | null>(null);
const { flash, flashMessage } = useFlash();

const { query, results, loading: searchLoading, error: searchError, total, searching, tableItems, tableLoading } = useTableSearch<Square>(
	squares,
	loading,
	() => squaresApi.listAll(),
	(sq, q) => `${sq.name} ${sq.game_type}`.toLowerCase().includes(q),
);

const showForm = ref(false);
const editing = ref<Square | null>(null);

async function load() {
	loading.value = true;
	error.value = null;
	try {
		const res = await squaresApi.getAll(page.value);
		squares.value = res.data;
		totalPages.value = res.total_pages;
		if (page.value > res.total_pages && res.total_pages > 0) {
			page.value = res.total_pages;
			await load();
			return;
		}
	} catch (err: any) {
		error.value = err.message || 'Failed to load squares';
		flashMessage('error', err.message || 'Failed to load squares');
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

function openEdit(square: Square) {
	editing.value = square;
	showForm.value = true;
}

function closeForm() {
	showForm.value = false;
	editing.value = null;
}

async function onSaved() {
	const wasEditing = !!editing.value;
	closeForm();
	flashMessage('success', wasEditing ? 'Square saved' : 'Square created');
	await load();
}

async function handleDelete(square: Square) {
	if (!confirm(`Delete square "${square.name}"?`)) return;
	try {
		await squaresApi.delete(square.id);
		flashMessage('success', 'Square deleted');
		await load();
	} catch (err: any) {
		flashMessage('error', err.message || 'Failed to delete square');
	}
}

onMounted(load);
</script>

<template>
	<div>
		<h1>Squares</h1>
		<button v-if="isAuthed()" @click="openCreate">+ New Square</button>

		<FlashMessage :flash="flash" />

		<SquareForm
			v-if="showForm"
			:initial="editing"
			@saved="onSaved"
			@cancel="closeForm"
		/>

		<input v-model="query" type="search" placeholder="Search squares..." style="margin: 0.75rem 0; padding: 0.25rem 0.5rem;" />

		<p v-if="searching && searchLoading && !tableItems.length">Searching squares...</p>
		<p v-else-if="searching && searchError && !tableItems.length" style="color: red;">{{ searchError }}</p>
		<p v-else-if="searching && !searchLoading && !searchError && !tableItems.length">No squares match "{{ query.trim() }}".</p>
		<p v-else-if="!searching && loading && !squares.length">Loading squares...</p>
		<p v-else-if="!searching && error && !squares.length" style="color: red;">{{ error }}</p>
		<p v-else-if="!searching && !loading && !error && !squares.length">No squares found.</p>

		<p v-if="searching && results.length" style="color: #6b7280; margin: 0.5rem 0;">{{ results.length }} of {{ total }} results</p>
		<p v-else-if="!searching && loading && squares.length" style="color: #6b7280; margin: 0.5rem 0;">Loading...</p>
		<p v-if="searching && searchLoading && results.length" style="color: #6b7280; margin: 0.5rem 0;">Searching...</p>

		<table v-if="tableItems.length" :class="{ 'is-loading': tableLoading }" style="border-collapse: collapse; margin: 0.75rem 0;">
			<thead>
				<tr>
					<th style="text-align: left; padding: 0.25rem 0.75rem 0.25rem 0;">ID</th>
					<th style="text-align: left; padding: 0.25rem 0.75rem 0.25rem 0;">Name</th>
					<th style="text-align: left; padding: 0.25rem 0.75rem 0.25rem 0;">Game Type</th>
					<th v-if="isAuthed()"></th>
				</tr>
			</thead>
			<tbody>
				<tr v-for="square in tableItems" :key="square.id">
					<td style="padding: 0.25rem 0.75rem 0.25rem 0;">{{ square.id }}</td>
					<td style="padding: 0.25rem 0.75rem 0.25rem 0;">{{ square.name }}</td>
					<td style="padding: 0.25rem 0.75rem 0.25rem 0;">{{ square.game_type === 'dlc' ? 'DLC' : 'Base Game' }}</td>
					<td v-if="isAuthed()" style="padding: 0.25rem 0;">
						<button @click="openEdit(square)">Edit</button>
						<button @click="handleDelete(square)">Delete</button>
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
