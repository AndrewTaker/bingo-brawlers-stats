<script setup lang="ts">
defineProps<{ title: string }>();
</script>

<template>
	<section class="card">
		<h3 class="card-title">{{ title }}</h3>
		<slot />
	</section>
</template>

<style scoped>
.card {
	background: #fff;
	border: 1px solid #e5e7eb;
	border-radius: 12px;
	padding: 1rem 1.25rem;
	box-shadow: 0 1px 3px rgba(16, 24, 40, 0.06);
}
.card-title {
	margin: 0 0 0.75rem;
	font-size: 0.78rem;
	font-weight: 600;
	text-transform: uppercase;
	letter-spacing: 0.05em;
	color: #6b7280;
}
</style>
