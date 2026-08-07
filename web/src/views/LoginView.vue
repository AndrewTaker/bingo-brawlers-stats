<script setup lang="ts">
import { ref } from 'vue';
import { useRouter } from 'vue-router';
import { authApi } from '../api/auth';
import { currentUser, setAuth, clearAuth } from '../auth';

const router = useRouter();

const username = ref('');
const password = ref('');
const error = ref<string | null>(null);
const loading = ref(false);

async function submit() {
	error.value = null;
	loading.value = true;
	try {
		const res = await authApi.login(username.value, password.value);
		setAuth(res.token, res.user);
		router.push('/players');
	} catch (err: any) {
		error.value = err.message || 'Login failed';
	} finally {
		loading.value = false;
	}
}

function logout() {
	clearAuth();
}
</script>

<template>
	<div style="max-width: 22rem;">
		<h1>Login</h1>

		<template v-if="currentUser">
			<p style="color: #6b7280;">
				Signed in as <strong>{{ currentUser.username }}</strong>
				({{ currentUser.is_superuser ? 'superuser' : 'user' }}).
			</p>
			<button @click="logout">Logout</button>
		</template>

		<form v-else @submit.prevent="submit" style="margin: 0.75rem 0; padding: 0.75rem; border: 1px solid #ccc;">
			<p>
				<label>Username<br /><input v-model="username" type="text" autocomplete="username" :disabled="loading" /></label>
			</p>
			<p>
				<label>Password<br /><input v-model="password" type="password" autocomplete="current-password" :disabled="loading" /></label>
			</p>
			<p v-if="error" style="color: red;">{{ error }}</p>
			<button type="submit" :disabled="loading || !username || !password">
				{{ loading ? 'Logging in...' : 'Login' }}
			</button>
		</form>
	</div>
</template>
