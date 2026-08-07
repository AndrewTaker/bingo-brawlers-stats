<script setup lang="ts">
import { onMounted, ref } from 'vue';
import { playersApi } from '../api/players';
import type { Player } from '../api/types';
import PlayerForm from '../components/PlayerForm.vue';
import Pagination from '../components/Pagination.vue';
import FlashMessage from '../components/FlashMessage.vue';
import { useFlash } from '../composables/useFlash';
import { useTableSearch } from '../composables/useTableSearch';
import { isAuthed } from '../auth';

const players = ref<Player[]>([]);
const page = ref(1);
const totalPages = ref(1);
const loading = ref(false);
const error = ref<string | null>(null);
const { flash, flashMessage } = useFlash();

const { query, results, loading: searchLoading, error: searchError, total, searching, tableItems, tableLoading } = useTableSearch<Player>(
	players,
	loading,
	() => playersApi.listAll(),
	(p, q) => `${p.name} ${p.country ?? ''} ${p.twitch_url ?? ''}`.toLowerCase().includes(q),
);

const showForm = ref(false);
const editing = ref<Player | null>(null);

async function load() {
	loading.value = true;
	error.value = null;
	try {
		const res = await playersApi.getAll(page.value);
		players.value = res.data;
		totalPages.value = res.total_pages;
		if (page.value > res.total_pages && res.total_pages > 0) {
			page.value = res.total_pages;
			await load();
			return;
		}
	} catch (err: any) {
		error.value = err.message || 'Failed to load players';
		flashMessage('error', err.message || 'Failed to load players');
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

function openEdit(player: Player) {
	editing.value = player;
	showForm.value = true;
}

function closeForm() {
	showForm.value = false;
	editing.value = null;
}

async function onSaved() {
	const wasEditing = !!editing.value;
	closeForm();
	flashMessage('success', wasEditing ? 'Player saved' : 'Player created');
	await load();
}

async function handleDelete(player: Player) {
	if (!confirm(`Delete player "${player.name}"?`)) return;
	try {
		await playersApi.delete(player.id);
		flashMessage('success', 'Player deleted');
		await load();
	} catch (err: any) {
		flashMessage('error', err.message || 'Failed to delete player');
	}
}

onMounted(load);
</script>

<template>
	<div>
		<h1>Players</h1>
		<button v-if="isAuthed()" @click="openCreate">+ New Player</button>

		<FlashMessage :flash="flash" />

		<PlayerForm
			v-if="showForm"
			:initial="editing"
			@saved="onSaved"
			@cancel="closeForm"
		/>

		<input v-model="query" type="search" placeholder="Search players (name, country, twitch)..." style="margin: 0.75rem 0; padding: 0.25rem 0.5rem;" />

		<p v-if="searching && searchLoading && !tableItems.length">Searching players...</p>
		<p v-else-if="searching && searchError && !tableItems.length" style="color: red;">{{ searchError }}</p>
		<p v-else-if="searching && !searchLoading && !searchError && !tableItems.length">No players match "{{ query.trim() }}".</p>
		<p v-else-if="!searching && loading && !players.length">Loading players...</p>
		<p v-else-if="!searching && error && !players.length" style="color: red;">{{ error }}</p>
		<p v-else-if="!searching && !loading && !error && !players.length">No players found.</p>

		<p v-if="searching && results.length" style="color: #6b7280; margin: 0.5rem 0;">{{ results.length }} of {{ total }} results</p>
		<p v-else-if="!searching && loading && players.length" style="color: #6b7280; margin: 0.5rem 0;">Loading...</p>
		<p v-if="searching && searchLoading && results.length" style="color: #6b7280; margin: 0.5rem 0;">Searching...</p>

		<table v-if="tableItems.length" :class="{ 'is-loading': tableLoading }" style="border-collapse: collapse; margin: 0.75rem 0;">
			<thead>
				<tr>
					<th style="text-align: left; padding: 0.25rem 0.75rem 0.25rem 0;">ID</th>
					<th style="text-align: left; padding: 0.25rem 0.75rem 0.25rem 0;">Name</th>
					<th style="text-align: left; padding: 0.25rem 0.75rem 0.25rem 0;">Country</th>
					<th style="text-align: left; padding: 0.25rem 0.75rem 0.25rem 0;">Twitch</th>
					<th v-if="isAuthed()"></th>
				</tr>
			</thead>
			<tbody>
				<tr v-for="player in tableItems" :key="player.id">
					<td style="padding: 0.25rem 0.75rem 0.25rem 0;">{{ player.id }}</td>
					<td style="padding: 0.25rem 0.75rem 0.25rem 0;">
						<RouterLink :to="`/players/${player.id}`">{{ player.name }}</RouterLink>
					</td>
					<td style="padding: 0.25rem 0.75rem 0.25rem 0;">{{ player.country || 'N/A' }}</td>
					<td style="padding: 0.25rem 0.75rem 0.25rem 0;">
						<a v-if="player.twitch_url" :href="player.twitch_url" target="_blank" rel="noopener">Twitch</a>
						<span v-else>N/A</span>
					</td>
					<td v-if="isAuthed()" style="padding: 0.25rem 0;">
						<button @click="openEdit(player)">Edit</button>
						<button @click="handleDelete(player)">Delete</button>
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
