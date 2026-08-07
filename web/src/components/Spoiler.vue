<script setup lang="ts">
import { computed, ref } from 'vue';
import { spoilersOn } from '../spoilers';

const props = withDefaults(
	defineProps<{ width?: string; block?: boolean; active?: boolean }>(),
	{ width: '6ch', block: false, active: true },
);

const hovered = ref(false);

const covered = computed(() => props.active && spoilersOn.value && !hovered.value);
</script>

<template>
	<span
		class="spoiler"
		:class="{ 'is-block': block, covered }"
		tabindex="0"
		@mouseenter="hovered = true"
		@mouseleave="hovered = false"
		@focusin="hovered = true"
		@focusout="hovered = false"
	>
		<span v-if="covered" class="cover" :style="block ? undefined : { width }" aria-hidden="true"></span>
		<span class="content"><slot /></span>
	</span>
</template>

<style scoped>
.spoiler {
	position: relative;
	border-radius: 4px;
}
.spoiler.is-block {
	display: block;
}
.spoiler.is-block .content {
	display: block;
	height: 100%;
}
.spoiler:not(.is-block).covered {
	display: inline-block;
}
.cover {
	position: absolute;
	inset: 0;
	display: block;
	background: #d1d5db;
	border-radius: 4px;
}
.spoiler:not(.is-block) .cover {
	position: static;
	display: inline-block;
	height: 1em;
	vertical-align: -0.15em;
}
.spoiler:not(.is-block).covered .content {
	position: absolute;
	width: 1px;
	height: 1px;
	margin: -1px;
	overflow: hidden;
	clip-path: inset(50%);
	white-space: nowrap;
}
</style>
