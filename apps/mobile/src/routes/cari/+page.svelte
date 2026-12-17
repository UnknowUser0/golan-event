<script lang="ts">
	import EventCard from '@golan/ui/EventCard.svelte';
	import type { EventHit, SearchResponse } from '@golan/ui/types';
	import { api, friendly } from '#lib/api.ts';
	import { covers } from '#lib/media.ts';

	let q = $state('');
	let gratis = $state(false);
	let hits = $state<EventHit[]>([]);
	let images = $state<Record<string, string>>({});
	let error = $state('');
	let searched = $state(false);
	let loading = $state(false);

	async function search(e?: Event) {
		e?.preventDefault();
		loading = true;
		error = '';
		try {
			const p = new URLSearchParams({ q: q.trim().slice(0, 200), page: '1', pageSize: '20' });
			if (gratis) p.set('freeOnly', 'true');
			const r = await api<SearchResponse>(`/api/public/v1/search/events?${p}`, { anonymous: true });
			hits = r.hits ?? [];
			images = await covers(hits.map((h) => h.coverMediaId));
			searched = true;
		} catch (err) {
			error = friendly(err);
		} finally {
			loading = false;
		}
	}
</script>

<h1>Cari acara</h1>
<form class="stack" onsubmit={search} role="search">
	<div class="field">
		<label for="q">Nama acara, artis, atau kota</label>
		<input id="q" type="search" bind:value={q} enterkeyhint="search" autocomplete="off" />
	</div>
	<label class="row check"><input type="checkbox" bind:checked={gratis} /> Hanya yang gratis</label>
	<button class="btn" disabled={loading}>{loading ? 'Mencari…' : 'Cari'}</button>
</form>

{#if error}
	<p class="alert error" role="alert">{error}</p>
{:else if searched && !hits.length}
	<p class="card muted">Tidak ada acara yang cocok. Coba kata lain.</p>
{/if}
<div class="stack results" aria-live="polite">
	{#each hits as h (h.id)}
		<EventCard event={h} cover={images[h.coverMediaId]} href="/acara?slug={encodeURIComponent(h.slug)}" />
	{/each}
</div>

<style>
	.check { font-weight: var(--weight-medium); font-size: var(--text-base); }
	.check input { width: 22px; min-height: 22px; }
	.results { margin-top: var(--space-4); }
</style>
