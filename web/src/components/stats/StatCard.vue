<script setup lang="ts">
import Spoiler from '../Spoiler.vue';

defineProps<{ label: string; value: string; sub?: string; spoiler?: boolean }>();
</script>

<template>
	<div class="stat">
		<div class="label">{{ label }}</div>
		<Spoiler block :active="!!spoiler">
			<div class="value">{{ value }}</div>
			<div v-if="sub" class="sub">{{ sub }}</div>
		</Spoiler>
	</div>
</template>

<style scoped>
.stat {
	background: #fff;
	border: 1px solid #e5e7eb;
	border-radius: 12px;
	padding: 0.9rem 1rem;
	box-shadow: 0 1px 3px rgba(16, 24, 40, 0.06);
}
.label {
	font-size: 0.72rem;
	font-weight: 600;
	text-transform: uppercase;
	letter-spacing: 0.04em;
	color: #6b7280;
}
.value {
	font-size: 1.55rem;
	font-weight: 700;
	color: #111827;
	margin-top: 0.2rem;
	line-height: 1.1;
}
.sub {
	font-size: 0.8rem;
	color: #9ca3af;
	margin-top: 0.1rem;
}
</style>
