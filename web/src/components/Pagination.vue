<script setup lang="ts">
defineProps<{ page: number; totalPages: number; disabled?: boolean }>();

const emit = defineEmits<{ (e: 'change', page: number): void }>();
</script>

<template>
	<div v-if="totalPages > 1" style="margin: 0.75rem 0;">
		<button :disabled="disabled || page <= 1" @click="emit('change', page - 1)">Prev</button>
		<span style="padding: 0 0.75rem;">Page {{ page }} / {{ totalPages }}</span>
		<button :disabled="disabled || page >= totalPages" @click="emit('change', page + 1)">Next</button>
	</div>
</template>
