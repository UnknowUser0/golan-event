<script lang="ts">
	import EventCard from '@golan/ui/EventCard.svelte';
	import type { GolanEvent } from '@golan/ui/types';
	import { api, friendly } from '#lib/api.ts';
	import { covers } from '#lib/media.ts';

	let events = $state<GolanEvent[]>([]);
	let images = $state<Record<string, string>>({});
	let next = $state('');
	let error = $state('');
	let loading = $state(true);

	async function more(token = '') {
		loading = true;
		error = '';
		try {
			const q = new URLSearchParams({ pageSize: '20' });
			if (token) q.set('pageToken', token);
			const r = await api<{ events?: GolanEvent[]; nextPageToken?: string }>(`/api/public/v1/events?${q}`, { anonymous: true });
			const got = r.events ?? [];
			events = token ? [...events, ...got] : got;
			next = r.nextPageToken ?? '';
			images = { ...images, ...(await covers(got.map((e) => e.coverMediaId))) };
		} catch (e) {
			error = friendly(e);
		} finally {
			loading = false;
		}
	}
	more();
</script>

<h1>Jelajah acara</h1>
{#if error}
	<div class="alert error" role="alert">{error} <button class="btn ghost" onclick={() => more()}>Coba lagi</button></div>
{:else if loading && !events.length}
	<div class="stack" aria-busy="true">{#each [1, 2, 3] as i (i)}<div class="card skeleton"></div>{/each}</div>
{:else if !events.length}
	<p class="card muted">Belum ada acara yang tayang. Cek lagi nanti, ya.</p>
{/if}
<div class="stack">
	{#each events as ev (ev.id)}
		<EventCard event={ev} cover={images[ev.coverMediaId]} href="/acara?slug={encodeURIComponent(ev.slug)}" />
	{/each}
</div>
{#if next}
	<p><button class="btn ghost wide" disabled={loading} onclick={() => more(next)}>{loading ? 'Memuat…' : 'Muat lebih banyak'}</button></p>
{/if}

<style>
	.skeleton { height: 240px; background: var(--color-primary-soft); }
	.wide { width: 100%; margin-top: var(--space-4); }
</style>
