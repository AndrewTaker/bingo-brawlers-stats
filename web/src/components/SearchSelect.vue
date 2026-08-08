<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue';

export interface SearchOption {
	id: number;
	label: string;
	badge?: string;
	badgeTone?: 'base' | 'dlc';
}

const props = withDefaults(
	defineProps<{
		modelValue: number | null;
		options: SearchOption[];
		placeholder?: string;
		disabled?: boolean;
		clearable?: boolean;
	}>(),
	{
		placeholder: 'Select...',
		disabled: false,
		clearable: false,
	},
);

const emit = defineEmits<{
	(e: 'update:modelValue', value: number | null): void;
}>();

const query = ref('');
const open = ref(false);
const highlightIndex = ref(0);
const rootRef = ref<HTMLElement | null>(null);
const optionEls = ref<(HTMLElement | null)[]>([]);

const selectedLabel = computed(() => {
	const opt = props.options.find((o) => o.id === props.modelValue);
	return opt ? opt.label : '';
});

const filtered = computed(() => {
	const q = query.value.trim().toLowerCase();
	if (!q) return props.options;
	return props.options.filter((o) => o.label.toLowerCase().includes(q));
});

const displayText = computed(() => (open.value ? query.value : selectedLabel.value));

function clampHighlight() {
	if (filtered.value.length === 0) {
		highlightIndex.value = 0;
		return;
	}
	highlightIndex.value = Math.max(0, Math.min(highlightIndex.value, filtered.value.length - 1));
}

function scrollHighlight() {
	nextTick(() => {
		optionEls.value[highlightIndex.value]?.scrollIntoView({ block: 'nearest' });
	});
}

function select(id: number) {
	emit('update:modelValue', id);
	open.value = false;
	query.value = props.options.find((o) => o.id === id)?.label ?? '';
}

function clear() {
	emit('update:modelValue', null);
	query.value = '';
	open.value = false;
}

function onFocus() {
	if (props.disabled) return;
	query.value = '';
	highlightIndex.value = Math.max(0, props.options.findIndex((o) => o.id === props.modelValue));
	open.value = true;
}

function onInput(e: Event) {
	query.value = (e.target as HTMLInputElement).value;
	highlightIndex.value = 0;
	open.value = true;
}

function onBlur() {
	setTimeout(() => {
		open.value = false;
		query.value = selectedLabel.value;
	}, 120);
}

function onKeydown(e: KeyboardEvent) {
	switch (e.key) {
		case 'ArrowDown':
			e.preventDefault();
			if (!open.value) {
				open.value = true;
				return;
			}
			highlightIndex.value = Math.min(highlightIndex.value + 1, Math.max(filtered.value.length - 1, 0));
			scrollHighlight();
			break;
		case 'ArrowUp':
			e.preventDefault();
			highlightIndex.value = Math.max(highlightIndex.value - 1, 0);
			scrollHighlight();
			break;
		case 'Enter':
			e.preventDefault();
			{
				const opt = filtered.value[highlightIndex.value];
				if (opt) select(opt.id);
			}
			break;
		case 'Escape':
			open.value = false;
			query.value = selectedLabel.value;
			break;
	}
}

function setOptionRef(el: unknown, i: number) {
	optionEls.value[i] = el as HTMLElement | null;
}

function onClickOutside(e: MouseEvent) {
	if (rootRef.value && !rootRef.value.contains(e.target as Node)) {
		open.value = false;
		query.value = selectedLabel.value;
	}
}

watch(filtered, clampHighlight);
watch(highlightIndex, scrollHighlight);

watch(
	() => props.modelValue,
	() => {
		if (!open.value) query.value = selectedLabel.value;
	},
);

onMounted(() => document.addEventListener('mousedown', onClickOutside));
onBeforeUnmount(() => document.removeEventListener('mousedown', onClickOutside));
</script>

<template>
	<div ref="rootRef" class="search-select">
		<input
			:value="displayText"
			:placeholder="placeholder"
			:disabled="disabled"
			autocomplete="off"
			role="combobox"
			:aria-expanded="open"
			:aria-controls="open ? 'search-select-list' : undefined"
			@focus="onFocus"
			@input="onInput"
			@blur="onBlur"
			@keydown="onKeydown"
		/>
		<button
			v-if="clearable && modelValue !== null"
			type="button"
			class="clear-btn"
			:disabled="disabled"
			aria-label="Clear selection"
			@mousedown.prevent
			@click="clear"
		>
			×
		</button>
		<ul v-if="open && !disabled" id="search-select-list" class="dropdown" role="listbox">
			<li
				v-for="(opt, i) in filtered"
				:key="opt.id"
				:ref="(el) => setOptionRef(el, i)"
				:class="{ highlighted: i === highlightIndex, selected: opt.id === modelValue }"
				role="option"
				:aria-selected="i === highlightIndex"
				@mousedown.prevent="select(opt.id)"
			>
				<span class="opt-label">{{ opt.label }}</span>
				<span v-if="opt.badge" class="opt-badge" :class="opt.badgeTone ? `tone-${opt.badgeTone}` : ''">{{ opt.badge }}</span>
			</li>
			<li v-if="!filtered.length" class="no-matches" role="option" aria-disabled="true">No matches</li>
		</ul>
	</div>
</template>

<style scoped>
.search-select {
	position: relative;
	display: inline-block;
	width: 100%;
	max-width: 24rem;
}

.search-select input {
	width: 100%;
	box-sizing: border-box;
	padding-right: 1.5rem;
}

.clear-btn {
	position: absolute;
	top: 50%;
	right: 0.25rem;
	transform: translateY(-50%);
	border: none;
	background: transparent;
	cursor: pointer;
	font-size: 1.1rem;
	line-height: 1;
	color: #6b7280;
	padding: 0 0.25rem;
}

.clear-btn:disabled {
	cursor: default;
	opacity: 0.5;
}

.dropdown {
	position: absolute;
	top: calc(100% + 2px);
	left: 0;
	right: 0;
	z-index: 20;
	margin: 0;
	padding: 0;
	list-style: none;
	background: #fff;
	border: 1px solid #ccc;
	max-height: 15rem;
	overflow-y: auto;
	box-shadow: 0 2px 6px rgba(0, 0, 0, 0.15);
}

.dropdown li {
	display: flex;
	align-items: center;
	gap: 0.5rem;
	padding: 0.3rem 0.5rem;
	cursor: pointer;
	white-space: nowrap;
	overflow: hidden;
	text-overflow: ellipsis;
}

.opt-label {
	flex: 1;
	overflow: hidden;
	text-overflow: ellipsis;
	white-space: nowrap;
}

.opt-badge {
	flex-shrink: 0;
	font-size: 0.68rem;
	font-weight: 600;
	text-transform: uppercase;
	letter-spacing: 0.03em;
	padding: 0.05rem 0.35rem;
	border-radius: 3px;
}

.opt-badge.tone-base {
	background: rgba(102, 187, 106, 0.18);
	color: #3a7d3d;
}

.opt-badge.tone-dlc {
	background: rgba(171, 71, 188, 0.18);
	color: #8e2f9e;
}

.dropdown li.highlighted .opt-badge {
	background: rgba(255, 255, 255, 0.25);
	color: #fff;
}

.dropdown li.highlighted {
	background: #5c6bc0;
	color: #fff;
}

.dropdown li.selected {
	font-weight: 600;
}

.dropdown li.no-matches {
	cursor: default;
	color: #6b7280;
}
</style>
