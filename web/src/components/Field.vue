<script setup lang="ts">
defineProps<{ label: string; required?: boolean }>();
</script>

<template>
	<div style="margin-bottom: 0.5rem;">
		<label>
			{{ label }}<span v-if="required"> *</span>
		</label>
		<br />
		<slot></slot>
	</div>
</template>
