import { computed, ref, shallowRef, watch, type Ref } from 'vue';

export interface TableSearch<T> {
	query: Ref<string>;
	results: Ref<T[]>;
	loading: Ref<boolean>;
	error: Ref<string | null>;
	total: Ref<number>;
	searching: Ref<boolean>;
	tableItems: Ref<T[]>;
	tableLoading: Ref<boolean>;
}

export function useTableSearch<T>(
	paginated: Ref<T[]>,
	paginatedLoading: Ref<boolean>,
	fetchAll: () => Promise<T[]>,
	match: (item: T, q: string) => boolean,
): TableSearch<T> {
	const query = ref('');
	const results = shallowRef<T[]>([]);
	const loading = ref(false);
	const error = ref<string | null>(null);
	const total = shallowRef<number>(0);
	let timer: ReturnType<typeof setTimeout> | undefined;
	let seq = 0;

	const searching = computed(() => query.value.trim() !== '');
	const tableItems = computed<T[]>(() => (searching.value ? results.value : paginated.value));
	const tableLoading = computed(() => (searching.value ? loading.value : paginatedLoading.value));

	watch(query, () => {
		clearTimeout(timer);
		const q = query.value.trim();
		const mySeq = ++seq;
		if (!q) {
			results.value = [];
			error.value = null;
			loading.value = false;
			return;
		}
		timer = setTimeout(async () => {
			loading.value = true;
			error.value = null;
			try {
				const all = await fetchAll();
				if (mySeq !== seq) return;
				const ql = q.toLowerCase();
				results.value = all.filter((item) => match(item, ql));
				total.value = all.length;
			} catch (err: any) {
				if (mySeq !== seq) return;
				error.value = err.message || 'Search failed';
				results.value = [];
			} finally {
				if (mySeq === seq) loading.value = false;
			}
		}, 300);
	});

	return { query, results, loading, error, total, searching, tableItems, tableLoading };
}
