<script setup lang="ts">
import { watch } from 'vue';
import { RouterLink, RouterView, useRouter } from 'vue-router';
import { spoilersOn, toggleSpoilers } from './spoilers';
import { currentUser, authRequired, clearAuth } from './auth';
import  Footer  from './components/Footer.vue'

const router = useRouter();

watch(authRequired, (required) => {
	if (required) {
		router.push('/login');
		authRequired.value = false;
	}
});

function logout() {
	clearAuth();
	router.push('/login');
}
</script>

<template>
  <div id="layout">
    <nav>
      <RouterLink to="/matches">Matches</RouterLink> |
      <RouterLink to="/players">Players</RouterLink> |
      <RouterLink to="/seasons">Seasons</RouterLink> |
      <RouterLink to="/squares">Squares</RouterLink> |
      <RouterLink to="/scores">Scores</RouterLink> |
      <RouterLink to="/stats">Stats</RouterLink>
      <template v-if="currentUser?.is_superuser">
        | <RouterLink to="/users">Users</RouterLink>
      </template>
      |
      <RouterLink to="/login">{{ currentUser ? currentUser.username : 'Login' }}</RouterLink>
      <template v-if="currentUser">
        | <button type="button" @click="logout">Logout</button>
      </template>
      <button type="button" class="spoiler-toggle" @click="toggleSpoilers">
        {{ spoilersOn ? 'Spoilers: On' : 'Spoilers: Off' }}
      </button>
    </nav>

    <main>
      <!-- The component matching the current route renders here -->
      <RouterView />
    </main>

    <Footer />


  </div>
</template>

<style scoped>
.spoiler-toggle {
	margin-left: 0.75rem;
}
</style>
