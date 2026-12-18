<script lang="ts">
	import { enhance } from '$app/forms';
	import EventCard from '@golan/ui/EventCard.svelte';
	import { formatDate, formatPrice, formatTime } from '@golan/ui/format';
	import Logo from '@golan/ui/Logo.svelte';
	const tones = ['biru', 'pink', 'sun', 'oranye'];
	let { data, form } = $props();
	const ev = $derived(data.ev);
	const tz = $derived(ev.timezone || 'Asia/Jakarta');
	let busy = $state(false);

	function saleState(t: { id: string; saleStartsAt?: string; saleEndsAt?: string }) {
		const start = t.saleStartsAt ? Date.parse(t.saleStartsAt) : 0;
		const end = t.saleEndsAt ? Date.parse(t.saleEndsAt) : Infinity;
		if (ev.status !== 'EVENT_STATUS_PUBLISHED') return { label: 'Belum dijual', open: false };
		if (data.now < start) return { label: `Dibuka ${formatDate(t.saleStartsAt!, tz)}, ${formatTime(t.saleStartsAt!, tz)}`, open: false };
		if (data.now > end) return { label: 'Penjualan ditutup', open: false };
		if (data.left[t.id] === 0) return { label: 'Habis', open: false };
		const n = data.left[t.id];
		return { label: n !== undefined && n <= 20 ? `Sisa ${n}` : 'Tersedia', open: true };
	}
	// Never offer more than the account limit, the order cap or what's left.
	const maxQty = (t: { id: string; perAccountLimit: number }) => Math.max(1, Math.min(t.perAccountLimit || 10, 10, data.left[t.id] ?? 10));
</script>

<svelte:head>
	<title>{ev.title} — Golan Event</title>
	<meta name="description" content={ev.summary} />
</svelte:head>

<article class="stack">
	{#if ev.status === 'EVENT_STATUS_DRAFT'}<p class="alert ok">Draf: hanya tim penyelenggara yang bisa melihat halaman ini.</p>{/if}
	{#if ev.status === 'EVENT_STATUS_CANCELLED'}<p class="alert error">Acara ini dibatalkan.</p>{/if}
	<header class="hero-block head-hero" class:has-cover={data.cover}>
		{#if data.cover}
			<img class="cover" src={data.cover} alt="" width="1600" height="900" />
		{:else}
			<div class="art" aria-hidden="true"><Logo size={320} word={false} /></div>
		{/if}
		<div class="title">
			<p class="chip org">{data.org.name}</p>
			<h1>{ev.title}</h1>
			<p class="muted">{ev.summary}</p>
		</div>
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

		<aside class="card" aria-labelledby="tiket">
			<h2 id="tiket">Tiket</h2>
			{#if ev.waitingRoom}
				<p class="hint">Acara ini ramai peminat. Pembelian lewat ruang tunggu supaya semua dapat giliran yang adil.</p>
				<a class="btn big go" href="/acara/{ev.slug || ev.id}/antre">{data.signedIn ? 'Masuk ruang tunggu' : 'Masuk untuk antre'}</a>
			{/if}
			{#each ev.tiers ?? [] as t, i (t.id)}
				{@const s = saleState(t)}
				<div class="tier">
					<div class="pill {s.open ? tones[i % 4] : 'off'}">
						<span>
							{t.name}
							<small>{t.description || s.label}</small>
						</span>
						<span class="price">{formatPrice(t.price?.idr)}</span>
					</div>
					<p class="status"><span class="badge {s.open ? 'good' : 'urgent'}">{s.label}</span></p>
					{#if s.open && !ev.waitingRoom}
						<form method="POST" action="?/beli" use:enhance={() => { busy = true; return async ({ update }) => { await update(); busy = false; }; }}>
							<input type="hidden" name="tierId" value={t.id} />
							<input type="hidden" name="key" value={data.buyKey} />
							<div class="row buy">
								<label class="sr-only" for="qty-{t.id}">Jumlah tiket {t.name}</label>
								<select id="qty-{t.id}" name="quantity">
									{#each Array.from({ length: maxQty(t) }, (_, i) => i + 1) as n}<option value={n}>{n} tiket</option>{/each}
								</select>
								<button class="btn" disabled={busy}>{data.signedIn ? 'Beli' : 'Masuk untuk beli'}</button>
							</div>
							{#if Number(t.price?.idr ?? 0) > 0}
								<details>
									<summary class="hint">Punya kode promo?</summary>
									<label class="sr-only" for="promo-{t.id}">Kode promo</label>
									<input id="promo-{t.id}" name="promoCode" autocomplete="off" maxlength="32" />
								</details>
							{/if}
							{#if form?.error && form.tierId === t.id}<p class="alert error" role="alert">{form.error}</p>{/if}
						</form>
					{/if}
				</div>
			{:else}
				<p class="muted">Tiket belum tersedia.</p>
			{/each}
			<p class="hint">Harga sudah final. Pembayaran lewat QRIS dari aplikasi bank atau e-wallet apa pun, tanpa biaya tambahan.</p>
		</aside>
	</div>
	{#if data.similar}
		{#await data.similar then s}
			{#if s.hits.length}
				<section aria-labelledby="serupa">
					<h2 id="serupa">Acara serupa</h2>
					<div class="grid">
						{#each s.hits as h (h.id)}
							<EventCard event={h} cover={s.covers[h.coverMediaId]?.card} />
						{/each}
					</div>
				</section>
			{/if}
		{/await}
	{/if}
</article>

<style>
	.head-hero { padding: 0; min-height: 220px; display: flex; align-items: flex-end; }
	.head-hero .art { position: absolute; right: -80px; top: -60px; pointer-events: none; }
	.cover { position: absolute; inset: 0; width: 100%; height: 100%; object-fit: cover; opacity: 0.55; }
	.title { position: relative; padding: var(--space-8) var(--space-6) var(--space-6); max-width: 46rem; }
	.title h1 { color: var(--color-on-hero); font-size: clamp(1.9rem, 6vw, 3rem); }
	.org { background: var(--kuning); color: var(--tinta); border: 0; margin-bottom: var(--space-3); }
	.go { width: 100%; margin-bottom: var(--space-4); }
	.status { margin: var(--space-1) 0 0 var(--space-4); }
	.pill.off { background: var(--color-primary-soft); color: var(--color-on-primary-soft); }
	.layout { display: grid; gap: var(--space-4); }
	@media (min-width: 860px) { .layout { grid-template-columns: 2fr 1fr; align-items: start; } }
	.tier { padding-block: var(--space-2); }
	.buy { margin-top: var(--space-2); }
	.buy select { width: auto; flex: 1; }
	.desc p { white-space: pre-line; }
</style>
