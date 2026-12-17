<script lang="ts">
	import { formatDate, formatPrice, formatTime } from '#lib/format.ts';
	let { data } = $props();
	const ev = $derived(data.ev);
	const tz = $derived(ev.timezone || 'Asia/Jakarta');

	function saleState(t: { saleStartsAt?: string; saleEndsAt?: string }) {
		const start = t.saleStartsAt ? Date.parse(t.saleStartsAt) : 0;
		const end = t.saleEndsAt ? Date.parse(t.saleEndsAt) : Infinity;
		if (data.now < start) return { label: `Dibuka ${formatDate(t.saleStartsAt!, tz)}, ${formatTime(t.saleStartsAt!, tz)}`, open: false };
		if (data.now > end) return { label: 'Penjualan ditutup', open: false };
		return { label: 'Tersedia', open: true };
	}
</script>

<svelte:head>
	<title>{ev.title} — Golan Event</title>
	<meta name="description" content={ev.summary} />
</svelte:head>

<article class="stack">
	{#if ev.status === 'EVENT_STATUS_DRAFT'}<p class="alert ok">Draf: hanya tim penyelenggara yang bisa melihat halaman ini.</p>{/if}
	{#if ev.status === 'EVENT_STATUS_CANCELLED'}<p class="alert error">Acara ini dibatalkan.</p>{/if}
	{#if data.cover}<img class="cover" src={data.cover} alt="" width="1600" height="900" />{/if}
	<header>
		<p class="muted">{data.org.name}</p>
		<h1>{ev.title}</h1>
		<p>{ev.summary}</p>
	</header>

	<div class="layout">
		<div class="stack">
			<section class="card">
				<h2>Waktu dan tempat</h2>
				<p>
					{formatDate(ev.startsAt, tz)}<br />
					{formatTime(ev.startsAt, tz)} – {formatTime(ev.endsAt, tz)}
				</p>
				{#if ev.venue?.onlineUrl}
					<p>Online. Tautan dikirim bersama tiket.</p>
				{:else}
					<p><strong>{ev.venue?.name}</strong><br />{ev.venue?.address}<br />{ev.venue?.city}</p>
				{/if}
			</section>
			{#if ev.description}
				<section class="card desc">
					<h2>Tentang acara</h2>
					<p>{ev.description}</p>
				</section>
			{/if}
		</div>

		<aside class="card">
			<h2>Tiket</h2>
			{#each ev.tiers ?? [] as t (t.id)}
				{@const s = saleState(t)}
				<div class="tier">
					<div>
						<strong>{t.name}</strong>
						{#if t.description}<p class="muted">{t.description}</p>{/if}
						<span class="badge {s.open ? '' : 'urgent'}">{s.label}</span>
					</div>
					<strong>{formatPrice(t.price?.idr)}</strong>
				</div>
			{:else}
				<p class="muted">Tiket belum tersedia.</p>
			{/each}
		</aside>
	</div>
</article>

<style>
	.cover { border-radius: var(--radius); aspect-ratio: 16 / 9; object-fit: cover; width: 100%; }
	.layout { display: grid; gap: var(--space-4); }
	@media (min-width: 860px) { .layout { grid-template-columns: 2fr 1fr; align-items: start; } }
	.tier { display: flex; justify-content: space-between; gap: var(--space-3); padding-block: var(--space-3); border-top: 1px solid var(--color-border); }
	.desc p { white-space: pre-line; }
</style>
