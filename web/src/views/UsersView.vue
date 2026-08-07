<script setup lang="ts">
import { onMounted, ref } from 'vue';
import { usersApi, type CreateUserPayload } from '../api/auth';
import type { User } from '../api/types';
import FlashMessage from '../components/FlashMessage.vue';
import { useFlash } from '../composables/useFlash';
import { isSuperuser } from '../auth';

const users = ref<User[]>([]);
const loading = ref(false);
const error = ref<string | null>(null);
const { flash, flashMessage } = useFlash();

const username = ref('');
const password = ref('');
const isSuper = ref(false);
const saving = ref(false);

async function load() {
	loading.value = true;
	error.value = null;
	try {
		const res = await usersApi.getAll();
		users.value = res.data;
	} catch (err: any) {
		error.value = err.message || 'Failed to load users';
		flashMessage('error', err.message || 'Failed to load users');
	} finally {
		loading.value = false;
	}
}

async function createUser() {
	error.value = null;
	saving.value = true;
	try {
		const payload: CreateUserPayload = { username: username.value, password: password.value };
		if (isSuper.value) payload.is_superuser = true;
		await usersApi.create(payload);
		username.value = '';
		password.value = '';
		isSuper.value = false;
		flashMessage('success', 'User created');
		await load();
	} catch (err: any) {
		error.value = err.message || 'Failed to create user';
		flashMessage('error', err.message || 'Failed to create user');
	} finally {
		saving.value = false;
	}
}

onMounted(load);
</script>

<template>
	<div style="max-width: 40rem;">
		<h1>Users</h1>

		<FlashMessage :flash="flash" />

		<p v-if="!isSuperuser()" style="color: red;">Only superusers can manage users.</p>

		<template v-else>
			<form @submit.prevent="createUser" style="margin: 0.75rem 0; padding: 0.75rem; border: 1px solid #ccc;">
				<p>
					<label>Username<br /><input v-model="username" type="text" :disabled="saving" required /></label>
				</p>
				<p>
					<label>Password<br /><input v-model="password" type="password" :disabled="saving" required /></label>
				</p>
				<p>
					<label><input v-model="isSuper" type="checkbox" :disabled="saving" /> Superuser</label>
				</p>
				<p v-if="error" style="color: red;">{{ error }}</p>
				<button type="submit" :disabled="saving || !username || !password">
					{{ saving ? 'Creating...' : 'Create User' }}
				</button>
			</form>

			<p v-if="loading && !users.length">Loading users...</p>
			<p v-else-if="error && !users.length" style="color: red;">{{ error }}</p>
			<p v-else-if="!loading && !error && !users.length">No users found.</p>

			<p v-if="loading && users.length" style="color: #6b7280; margin: 0.5rem 0;">Loading...</p>

			<table v-if="users.length" :class="{ 'is-loading': loading }" style="border-collapse: collapse; margin: 0.75rem 0;">
				<thead>
					<tr>
						<th style="text-align: left; padding: 0.25rem 0.75rem 0.25rem 0;">ID</th>
						<th style="text-align: left; padding: 0.25rem 0.75rem 0.25rem 0;">Username</th>
						<th style="text-align: left; padding: 0.25rem 0.75rem 0.25rem 0;">Role</th>
						<th style="text-align: left; padding: 0.25rem 0.75rem 0.25rem 0;">Created</th>
					</tr>
				</thead>
				<tbody>
					<tr v-for="u in users" :key="u.id">
						<td style="padding: 0.25rem 0.75rem 0.25rem 0;">{{ u.id }}</td>
						<td style="padding: 0.25rem 0.75rem 0.25rem 0;">{{ u.username }}</td>
						<td style="padding: 0.25rem 0.75rem 0.25rem 0;">{{ u.is_superuser ? 'Superuser' : 'User' }}</td>
						<td style="padding: 0.25rem 0.75rem 0.25rem 0;">{{ u.created_at }}</td>
					</tr>
				</tbody>
			</table>
		</template>
	</div>
</template>

<style scoped>
.is-loading {
	opacity: 0.55;
	transition: opacity 0.15s;
}
</style>
