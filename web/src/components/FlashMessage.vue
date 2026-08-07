<script setup lang="ts">
import type { Flash } from '../composables/useFlash';

defineProps<{ flash: Flash | null }>();
</script>

<template>
	<p
		v-if="flash"
		role="status"
		:style="{
			margin: '0.5rem 0',
			padding: '0.5rem 0.75rem',
			border: '1px solid',
			borderRadius: '4px',
			backgroundColor: flash.type === 'success' ? '#ecfdf5' : '#fef2f2',
			borderColor: flash.type === 'success' ? '#10b981' : '#ef4444',
			color: flash.type === 'success' ? '#065f46' : '#991b1b',
		}"
	>
		{{ flash.text }}
	</p>
</template>
