<script setup lang="ts">
import { onMounted, ref } from 'vue';
import { RouterLink } from 'vue-router';
import { matchesApi } from '../api/matches';
import type { Match } from '../api/types';
import MatchForm from '../components/MatchForm.vue';
import Pagination from '../components/Pagination.vue';
import Spoiler from '../components/Spoiler.vue';
import FlashMessage from '../components/FlashMessage.vue';
import { useFlash } from '../composables/useFlash';
import { useTableSearch } from '../composables/useTableSearch';
import { formatClock, gameTypeLabel } from '../components/stats/palette';
import { isAuthed } from '../auth';

const matches = ref<Match[]>([]);
const page = ref(1);
const totalPages = ref(1);
const loading = ref(false);
const error = ref<string | null>(null);
const { flash, flashMessage } = useFlash();

const { query, results, loading: searchLoading, error: searchError, total, searching, tableItems, tableLoading } = useTableSearch<Match>(
	matches,
	loading,
	() => matchesApi.listAll(),
	(m, q) => `${m.player_one.name} ${m.player_two.name} s${m.season.number} season ${m.season.number} ${m.game_type}`.toLowerCase().includes(q),
);

const showForm = ref(false);
const editing = ref<Match | null>(null);

async function load() {
	loading.value = true;
	error.value = null;
	try {
		const res = await matchesApi.getAll(page.value);
		matches.value = res.data;
		totalPages.value = res.total_pages;
		if (page.value > res.total_pages && res.total_pages > 0) {
			page.value = res.total_pages;
			await load();
			return;
		}
	} catch (err: any) {
		error.value = err.message || 'Failed to load matches';
		flashMessage('error', err.message || 'Failed to load matches');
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

function openEdit(match: Match) {
	editing.value = match;
	showForm.value = true;
}

function closeForm() {
	showForm.value = false;
	editing.value = null;
}

async function onSaved() {
	const wasEditing = !!editing.value;
	closeForm();
	flashMessage('success', wasEditing ? 'Match saved' : 'Match created');
	await load();
}

async function handleDelete(match: Match) {
	if (!confirm(`Delete match "${match.player_one.name} vs ${match.player_two.name}"?`)) return;
	try {
		await matchesApi.delete(match.id);
		flashMessage('success', 'Match deleted');
		await load();
	} catch (err: any) {
		flashMessage('error', err.message || 'Failed to delete match');
	}
}

onMounted(load);
</script>

<template>
	<div>
		<h1>Matches</h1>
		<button v-if="isAuthed()" @click="openCreate">+ New Match</button>

		<FlashMessage :flash="flash" />

		<MatchForm
			v-if="showForm"
			:initial="editing"
			@saved="onSaved"
			@cancel="closeForm"
		/>

		<input v-model="query" type="search" placeholder="Search matches (players, season)..." style="margin: 0.75rem 0; padding: 0.25rem 0.5rem;" />

		<p v-if="searching && searchLoading && !tableItems.length">Searching matches...</p>
		<p v-else-if="searching && searchError && !tableItems.length" style="color: red;">{{ searchError }}</p>
		<p v-else-if="searching && !searchLoading && !searchError && !tableItems.length">No matches match "{{ query.trim() }}".</p>
		<p v-else-if="!searching && loading && !matches.length">Loading matches...</p>
		<p v-else-if="!searching && error && !matches.length" style="color: red;">{{ error }}</p>
		<p v-else-if="!searching && !loading && !error && !matches.length">No matches found.</p>

		<p v-if="searching && results.length" style="color: #6b7280; margin: 0.5rem 0;">{{ results.length }} of {{ total }} results</p>
		<p v-else-if="!searching && loading && matches.length" style="color: #6b7280; margin: 0.5rem 0;">Loading...</p>
		<p v-if="searching && searchLoading && results.length" style="color: #6b7280; margin: 0.5rem 0;">Searching...</p>

		<table v-if="tableItems.length" :class="{ 'is-loading': tableLoading }" style="border-collapse: collapse; margin: 0.75rem 0;">
			<thead>
				<tr>
					<th style="text-align: left; padding: 0.25rem 0.75rem 0.25rem 0;">ID</th>
					<th style="text-align: left; padding: 0.25rem 0.75rem 0.25rem 0;">Season</th>
					<th style="text-align: left; padding: 0.25rem 0.75rem 0.25rem 0;">Players</th>
					<th style="text-align: left; padding: 0.25rem 0.75rem 0.25rem 0;">Winner</th>
					<th style="text-align: left; padding: 0.25rem 0.75rem 0.25rem 0;">Condition</th>
					<th style="text-align: left; padding: 0.25rem 0.75rem 0.25rem 0;">Type</th>
					<th style="text-align: left; padding: 0.25rem 0.75rem 0.25rem 0;">Duration</th>
					<th style="text-align: left; padding: 0.25rem 0.75rem 0.25rem 0;">Played At</th>
					<th v-if="isAuthed()"></th>
				</tr>
			</thead>
			<tbody>
				<tr v-for="match in tableItems" :key="match.id">
					<td style="padding: 0.25rem 0.75rem 0.25rem 0;">{{ match.id }}</td>
					<td style="padding: 0.25rem 0.75rem 0.25rem 0;">S{{ match.season.number }}</td>
					<td style="padding: 0.25rem 0.75rem 0.25rem 0;">
						<RouterLink :to="`/matches/${match.id}`" class="match-link">
							{{ match.player_one.name }} (<Spoiler width="4ch">{{ match.player_one.points }}</Spoiler>) vs
							{{ match.player_two.name }} (<Spoiler width="4ch">{{ match.player_two.points }}</Spoiler>)
						</RouterLink>
					</td>
					<td style="padding: 0.25rem 0.75rem 0.25rem 0;"><Spoiler width="14ch">{{ match.winner?.name || '—' }}</Spoiler></td>
					<td style="padding: 0.25rem 0.75rem 0.25rem 0;">{{ match.win_condition === 'line' ? 'Line' : 'Majority' }}</td>
					<td style="padding: 0.25rem 0.75rem 0.25rem 0;">{{ gameTypeLabel(match.game_type) }}</td>
					<td style="padding: 0.25rem 0.75rem 0.25rem 0;">{{ formatClock(match.duration) }}</td>
					<td style="padding: 0.25rem 0.75rem 0.25rem 0;">{{ match.played_at }}</td>
					<td v-if="isAuthed()" style="padding: 0.25rem 0;">
						<button @click="openEdit(match)">Edit</button>
						<button @click="handleDelete(match)">Delete</button>
					</td>
				</tr>
			</tbody>
		</table>

		<Pagination v-if="!searching" :page="page" :total-pages="totalPages" :disabled="loading" @change="onPageChange" />
	</div>
</template>

<style scoped>
.match-link {
	text-decoration: none;
	color: inherit;
}
.match-link:hover {
	text-decoration: underline;
}
.is-loading {
	opacity: 0.55;
	transition: opacity 0.15s;
}
</style>
