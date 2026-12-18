<script lang="ts" module>
	export type EventPick = { id: string; title: string; slug: string; city: string; venue: string; startsAt: string; timezone: string; category: string; cover: string };
</script>

<script lang="ts">
	import { onMount } from 'svelte';
	import Icon from '@golan/ui/Icon.svelte';
	import { portal } from '@golan/ui/floating';
	import { formatShort } from '@golan/ui/format';
	// A modal that lists events on sale as cards (cover, title, date, place), so nobody has to paste a link.
	let { onPick, onCancel }: { onPick: (e: EventPick) => void; onCancel: () => void } = $props();
	let q = $state('');
	let events = $state<EventPick[]>([]);
	let next = $state(0);
	let loading = $state(false);
	let failed = $state(false);
	let input = $state<HTMLInputElement>();
	let timer: ReturnType<typeof setTimeout>;
	let seq = 0;

	async function load(more = false) {
		const mine = ++seq;
		loading = true;
		failed = false;
		try {
			const r = await fetch(`/admin/moderasi/acara?q=${encodeURIComponent(q)}${more && next ? `&page=${next}` : ''}`);
			if (!r.ok) throw new Error();
			const d: { events: EventPick[]; next: number } = await r.json();
			if (mine !== seq) return;
			events = more ? [...events, ...d.events] : d.events;
			next = d.next;
		} catch {
			if (mine === seq) failed = true;
		} finally {
			if (mine === seq) loading = false;
		}
	}
	const search = () => { clearTimeout(timer); timer = setTimeout(() => load(), 250); };
	onMount(() => { load(); input?.focus(); return () => clearTimeout(timer); });
</script>

<div class="golan-modal" role="presentation" use:portal onkeydown={(e) => e.key === 'Escape' && onCancel()} onpointerdown={(e) => e.target === e.currentTarget && onCancel()}>
	<div class="golan-modal-box box" role="dialog" aria-modal="true" aria-label="Pilih acara">
		<div class="top">
			<h2>Pilih acara</h2>
			<button type="button" class="x" aria-label="Tutup" onclick={onCancel}><Icon name="x" size={18} /></button>
		</div>
		<label class="sr-only" for="evq">Cari judul, kota atau kategori</label>
		<input id="evq" bind:this={input} type="search" placeholder="Cari judul, kota atau kategori" maxlength="80" bind:value={q} oninput={search} />
		<div class="grid" aria-busy={loading}>
			{#each events as e (e.id)}
				<button type="button" class="ev" onclick={() => onPick(e)}>
					<span class="cov" style:background-image={e.cover ? `url(${e.cover})` : undefined}>{#if !e.cover}<Icon name="ticket" size={26} />{/if}</span>
					<strong>{e.title}</strong>
					<small class="muted">{formatShort(e.startsAt, e.timezone)}</small>
					<small class="muted">{[e.venue, e.city].filter(Boolean).join(', ') || 'Online'}</small>
				</button>
			{/each}
		</div>
		{#if failed}<p class="note" role="alert">Daftar acara gagal dimuat. <button type="button" class="lnk" onclick={() => load()}>Coba lagi</button></p>
		{:else if loading && !events.length}<p class="note">Memuat…</p>
		{:else if !events.length}<p class="note">Tidak ada acara tayang yang cocok.</p>{/if}
		{#if next && !failed}<div class="more"><button type="button" class="btn soft" disabled={loading} onclick={() => load(true)}>{loading ? 'Memuat…' : 'Muat lagi'}</button></div>{/if}
	</div>
</div>

<style>
	.box { width: min(46rem, 100%); max-height: min(90dvh, 44rem); overflow-y: auto; overscroll-behavior: contain; display: grid; gap: var(--space-3); align-content: start; padding: var(--space-4); }
	.top { display: flex; align-items: center; justify-content: space-between; gap: var(--space-3); }
	h2 { margin: 0; font-size: var(--text-lg); }
	.x { width: 40px; height: 40px; display: grid; place-items: center; border: 0; border-radius: 50%; background: var(--color-primary-soft); color: var(--color-on-primary-soft); cursor: pointer; }
	.grid { display: grid; grid-template-columns: repeat(auto-fill, minmax(13rem, 1fr)); gap: var(--space-3); }
	.ev { display: grid; gap: 2px; align-content: start; padding: 0 0 var(--space-3); border: 2px solid var(--color-border); border-radius: 16px; background: var(--color-surface); color: inherit; font: inherit; text-align: left; cursor: pointer; overflow: hidden; transition: border-color var(--duration-fast), translate var(--duration-base) var(--ease-out); }
	.ev > :not(.cov) { margin-inline: var(--space-3); }
	.ev:hover, .ev:focus-visible { border-color: var(--color-text); translate: 0 -2px; outline: none; }
	.ev:focus-visible { outline: 3px solid var(--color-focus); outline-offset: 2px; }
	.cov { aspect-ratio: 16 / 9; display: grid; place-items: center; background: var(--color-primary-soft) center / cover; color: var(--color-text-muted); margin-bottom: var(--space-2); }
	.ev strong { overflow-wrap: anywhere; }
	.ev small { overflow-wrap: anywhere; }
	.note { margin: 0; color: var(--color-text-muted); font-size: var(--text-sm); text-align: center; }
	.lnk { border: 0; background: none; color: var(--color-link); font: inherit; font-weight: var(--weight-bold); cursor: pointer; text-decoration: underline; }
	.more { display: grid; justify-items: center; }
</style>
