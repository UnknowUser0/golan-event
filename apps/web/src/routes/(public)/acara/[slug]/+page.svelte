<script lang="ts">
	import Disclosure from '@golan/ui/Disclosure.svelte';
	import Select from '@golan/ui/Select.svelte';
	import { enhance } from '$app/forms';
	import EventCard from '@golan/ui/EventCard.svelte';
	import { formatDate, formatPrice, formatTime } from '@golan/ui/format';
	import Icon from '@golan/ui/Icon.svelte';
	import Words from '@golan/ui/Words.svelte';
	import { reveal } from '@golan/ui/motion';
	import { placeholderCover } from '@golan/ui/images';
	import Logo from '@golan/ui/Logo.svelte';
	import Seo from '#lib/Seo.svelte';
	import { goto } from '$app/navigation';
	import { eventDays } from '#lib/days.ts';
	const tones = ['var(--biru)', 'var(--merah-muda)', 'var(--kuning)', 'var(--color-primary)'];
	let { data, form } = $props();
	const ev = $derived(data.ev);
	// Seats left refresh slowly while the tab is open; war events skip it (the queue meters them).
	let fresh = $state<Record<string, number>>({});
	const left = $derived({ ...data.left, ...fresh });
	$effect(() => {
		data.left;
		fresh = {};
	});
	$effect(() => {
		if (ev.waitingRoom || !ev.tiers?.length) return;
		const q = ev.tiers.map((x) => `tier_ids=${encodeURIComponent(x.id)}`).join('&');
		const t = setInterval(async () => {
			if (document.visibilityState !== 'visible') return;
			const r = await fetch(`/acara/${ev.id}/stok?${q}`).catch(() => null);
			if (r?.ok) fresh = await r.json();
		}, 20_000);
		return () => clearInterval(t);
	});
	const tz = $derived(ev.timezone || 'Asia/Jakarta');
	let busy = $state(false);
	// Back to where they came from; a fresh tab has no history, so go to search.
	function back(e: MouseEvent) {
		if (history.length > 1) {
			e.preventDefault();
			history.back();
		} else goto('/cari');
	}
	const days = $derived(eventDays(ev.startsAt, ev.endsAt, tz));
	const eventLd = $derived({
		'@context': 'https://schema.org',
		'@type': 'Event',
		name: ev.title,
		description: ev.summary || undefined,
		startDate: ev.startsAt,
		endDate: ev.endsAt,
		eventStatus: 'https://schema.org/EventScheduled',
		eventAttendanceMode: ev.venue?.onlineUrl ? 'https://schema.org/OnlineEventAttendanceMode' : 'https://schema.org/OfflineEventAttendanceMode',
		location: ev.venue?.onlineUrl
			? { '@type': 'VirtualLocation', url: ev.venue.onlineUrl }
			: { '@type': 'Place', name: ev.venue?.name, address: { '@type': 'PostalAddress', streetAddress: ev.venue?.address, addressLocality: ev.venue?.city, addressCountry: 'ID' } },
		image: data.cover || undefined,
		organizer: { '@type': 'Organization', name: data.org.name },
		offers: (ev.tiers ?? []).map((t) => ({
			'@type': 'Offer',
			name: t.name,
			price: t.price?.idr ?? '0',
			priceCurrency: 'IDR',
			availability: left[t.id] === 0 ? 'https://schema.org/SoldOut' : 'https://schema.org/InStock',
			validFrom: t.saleStartsAt || undefined
		}))
	});

	function saleState(t: { id: string; saleStartsAt?: string; saleEndsAt?: string }) {
		const start = t.saleStartsAt ? Date.parse(t.saleStartsAt) : 0;
		const end = t.saleEndsAt ? Date.parse(t.saleEndsAt) : Infinity;
		if (ev.status !== 'EVENT_STATUS_PUBLISHED') return { label: 'Belum dijual', open: false };
		if (data.now < start) return { label: `Dibuka ${formatDate(t.saleStartsAt!, tz)}, ${formatTime(t.saleStartsAt!, tz)}`, open: false };
		if (data.now > end) return { label: 'Penjualan ditutup', open: false };
		if (left[t.id] === 0) return { label: 'Habis', open: false };
		const n = left[t.id];
		return { label: n !== undefined && n <= 20 ? `Sisa ${n}` : 'Tersedia', open: true };
	}
	const fmt = (o: Intl.DateTimeFormatOptions) => new Intl.DateTimeFormat('id-ID', { timeZone: tz, ...o }).format(new Date(ev.startsAt));
	const prices = $derived((ev.tiers ?? []).map((t) => Number(t.price?.idr ?? 0)));
	const from = $derived(prices.length ? Math.min(...prices) : null);
	const mapUrl = $derived(`https://www.google.com/maps/search/?api=1&query=${encodeURIComponent(`${ev.venue?.name ?? ''} ${ev.venue?.address ?? ''} ${ev.venue?.city ?? ''}`)}`);
	// Never offer more than the account limit, the order cap or what's left.
	const maxQty = (t: { id: string; perAccountLimit: number }) => Math.max(1, Math.min(t.perAccountLimit || 10, 10, left[t.id] ?? 10));
</script>

<!-- Preview card and Google rich result for this one event. -->
<Seo
	title="{ev.title} — Golan Event"
	description={ev.summary || `${ev.title}, ${formatDate(ev.startsAt, tz)}. Beli tiket di Golan Event.`}
	image={data.cover || placeholderCover(ev.category, ev.id)}
	path="/acara/{ev.id}"
	noindex={ev.status !== 'EVENT_STATUS_PUBLISHED'}
	jsonLd={ev.status === 'EVENT_STATUS_PUBLISHED' ? [eventLd] : []}
/>

<article class="page">
	<div class="bar">
		<a class="btn ghost" href="/cari" onclick={back}><Icon name="arrow-left" size={18} /> Kembali</a>
		<form method="POST" action={data.saved ? '?/hapus' : '?/simpan'} use:enhance>
			<input type="hidden" name="eventId" value={ev.id} />
			<button class="btn save" class:on={data.saved} aria-pressed={data.saved}><span class="star"><Icon name="star" size={18} /></span> {data.saved ? 'Tersimpan' : 'Simpan acara'}</button>
		</form>
	</div>
	{#if ev.status === 'EVENT_STATUS_DRAFT'}<p class="alert ok">Draf: hanya tim penyelenggara yang bisa melihat halaman ini.</p>{/if}
	{#if ev.status === 'EVENT_STATUS_CANCELLED'}<p class="alert error">Acara ini dibatalkan.</p>{/if}

	<figure class="frame">
		<img src={data.cover || placeholderCover(ev.category, ev.id)} alt="" width="1600" height="700" />
		{#if !data.cover}<div class="art parallax" aria-hidden="true"><Logo size={200} word={false} /></div>{/if}
	</figure>

	<header class="head">
		<a class="chip org" href="/o/{data.org.id}">{data.org.name}</a>
		<h1><Words text={ev.title} /></h1>
		{#if ev.summary}<p class="lead">{ev.summary}</p>{/if}
	</header>

	<section class="facts" aria-label="Ringkasan acara">
		<div class="fact">
			<span class="fi"><Icon name="calendar" size={20} /></span>
			<span><strong>{fmt({ weekday: 'long', day: 'numeric', month: 'long', year: 'numeric' })}</strong>{#if days > 1}<small>sampai {new Intl.DateTimeFormat('id-ID', { timeZone: tz, weekday: 'long', day: 'numeric', month: 'long', year: 'numeric' }).format(new Date(ev.endsAt))}</small>{/if}</span>
		</div>
		<div class="fact">
			<span class="fi"><Icon name="clock" size={20} /></span>
			<span><strong>{formatTime(ev.startsAt, tz)} – {formatTime(ev.endsAt, tz)}</strong>{#if days > 1}<small>jam mulai hari pertama</small>{/if}</span>
		</div>
		<div class="fact">
			<span class="fi"><Icon name={ev.venue?.onlineUrl ? 'smartphone' : 'pin'} size={20} /></span>
			<span>{#if ev.venue?.onlineUrl}<strong>Online</strong><small>tautan dikirim bersama tiket</small>{:else}<strong>{ev.venue?.name}</strong><small>{ev.venue?.city}</small>{/if}</span>
		</div>
	</section>

	<div class="layout">
		<div class="stack">
			{#if ev.description}
				<section class="card desc" use:reveal>
					<h2>Tentang acara</h2>
					<p>{ev.description}</p>
				</section>
			{/if}
			{#if ev.speakers?.length}
				<section class="card" use:reveal>
					<h2>Pengisi acara</h2>
					<ul class="people">
						{#each ev.speakers as s}
							<li><span class="av" aria-hidden="true"><Icon name="mic" size={20} /></span><div><strong>{s.name}</strong>{#if s.title}<span class="muted"> · {s.title}</span>{/if}{#if s.bio}<p class="muted">{s.bio}</p>{/if}</div></li>
						{/each}
					</ul>
				</section>
			{/if}
			{#if ev.rundown?.length}
				<section class="card" use:reveal>
					<h2>Rundown</h2>
					<ol class="run">
						{#each ev.rundown as r}
							<li><time>{formatTime(r.startsAt, tz)}</time><div><strong>{r.title}</strong>{#if r.description}<p class="muted">{r.description}</p>{/if}</div></li>
						{/each}
					</ol>
				</section>
			{/if}
			{#if !ev.venue?.onlineUrl}
				<section class="card" use:reveal>
					<h2>Lokasi</h2>
					<p><strong>{ev.venue?.name}</strong><br />{ev.venue?.address}<br />{ev.venue?.city}</p>
					<a class="btn ghost" href={mapUrl} target="_blank" rel="noopener noreferrer"><Icon name="pin" size={18} /> Buka di peta</a>
				</section>
			{/if}
		</div>

		<aside class="side" id="tiket" aria-labelledby="tiket-h">
			<h2 id="tiket-h">Tiket</h2>
			{#if ev.waitingRoom}
				<div class="war">
					<p class="hint">{ev.lottery ? 'Acara ini ramai peminat. Yang masuk ruang tunggu sebelum penjualan dibuka diundi urutannya, jadi tidak perlu berebut detik pertama.' : 'Acara ini ramai peminat. Antreannya siapa cepat dia dapat: urutanmu sesuai waktu masuk ruang tunggu.'}</p>
					<a class="btn big go" href="/acara/{ev.id}/antre">{data.signedIn ? 'Masuk ruang tunggu' : 'Masuk untuk antre'}</a>
				</div>
			{/if}
			{#each ev.tiers ?? [] as t, i (t.id)}
				{@const s = saleState(t)}
				<div class="ticket" class:off={!s.open} style="--tone: {tones[i % 4]}">
					<div class="t-head">
						<span class="t-name"><strong>{t.name}</strong>{#if t.description}<small>{t.description}</small>{/if}</span>
						<span class="price">{formatPrice(t.price?.idr)}</span>
					</div>
					<p class="status"><span class="badge {s.open ? 'good' : 'urgent'}">{s.label}</span>{#if t.day}<span class="badge">Hanya hari ke-{t.day}</span>{:else if days > 1}<span class="badge">Semua hari</span>{/if}</p>
					{#if s.open && !ev.waitingRoom}
						<form method="POST" action="?/beli" use:enhance={() => { busy = true; return async ({ update }) => { await update(); busy = false; }; }}>
							<input type="hidden" name="tierId" value={t.id} />
							<input type="hidden" name="key" value={data.buyKey} />
							<div class="row buy">
								<label class="sr-only" for="qty-{t.id}">Jumlah tiket {t.name}</label>
								<Select id="qty-{t.id}" name="quantity" value="1" label="Jumlah tiket {t.name}" options={Array.from({ length: maxQty(t) }, (_, i) => ({ value: String(i + 1), label: `${i + 1} tiket` }))} />
								<button class="btn" disabled={busy}>{data.signedIn ? 'Beli' : 'Masuk untuk beli'} <Icon name="arrow-right" size={18} /></button>
							</div>
							{#if Number(t.price?.idr ?? 0) > 0}
								<Disclosure title="Punya kode promo?">
									<label class="sr-only" for="promo-{t.id}">Kode promo</label>
									<input id="promo-{t.id}" name="promoCode" autocomplete="off" maxlength="32" data-filter="code" />
								</Disclosure>
							{/if}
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
						{#each s.hits.slice(0, 3) as h (h.id)}
							<EventCard event={h} cover={s.covers[h.coverMediaId]?.card} />
						{/each}
					</div>
				</section>
			{/if}
		{/await}
	{/if}
</article>

{#if ev.status === 'EVENT_STATUS_PUBLISHED' && from !== null}
	<div class="cta">
		<span><small>Mulai dari</small><strong>{from === 0 ? 'Gratis' : formatPrice(String(from))}</strong></span>
		<a class="btn" href="#tiket">Lihat tiket</a>
	</div>
{/if}

<style>
	.page { display: grid; gap: var(--space-6); }
	/* Solid, so it never reads as the see-through Back button; the star pops when it flips. */
	.save { background: var(--kuning); color: var(--tinta); border: 2px solid var(--color-text); box-shadow: 3px 4px 0 var(--color-text); }
	.save:hover { transform: translate(-1px, -2px); box-shadow: 4px 6px 0 var(--color-text); }
	.save:active:not(:disabled) { transform: translate(3px, 4px); box-shadow: 0 0 0 var(--color-text); }
	.save.on { background: var(--tinta); color: #fff; }
	.save.on .star { color: var(--kuning); }
	.save.on .star :global(svg) { fill: currentColor; }
	.save .star { display: inline-flex; }
	.save:active .star { animation: pop 0.4s var(--ease-out); }
	@keyframes pop { 0% { scale: 1; rotate: 0deg; } 40% { scale: 1.6; rotate: 25deg; } 100% { scale: 1; rotate: 0deg; } }
	@media (prefers-reduced-motion: reduce) { .save:active .star { animation: none; } }
	.bar { display: flex; justify-content: space-between; align-items: center; gap: var(--space-3); }
	.frame { position: relative; margin: 0; aspect-ratio: 16 / 9; border-radius: 28px; overflow: hidden; border: 2px solid var(--color-text); box-shadow: 6px 6px 0 var(--color-text); background: var(--color-hero); }
	@media (min-width: 860px) { .frame { aspect-ratio: 16 / 6; } }
	.frame img { width: 100%; height: 100%; object-fit: cover; display: block; }
	.frame .art { position: absolute; right: -30px; top: -30px; color: #fff; pointer-events: none; }
	.head { display: grid; gap: var(--space-3); justify-items: start; max-width: 52rem; }
	.head h1 { font-size: clamp(2rem, 6vw, 3.4rem); margin: 0; }
	.lead { margin: 0; font-size: var(--text-lg); color: var(--color-text-muted); }
	a.org { text-decoration: none; }
	.org { background: var(--kuning); color: var(--tinta); border: 0; }
	.facts { display: grid; grid-template-columns: repeat(auto-fit, minmax(220px, 1fr)); border: 1.5px solid var(--color-border); border-radius: 20px; background: var(--color-surface); overflow: hidden; }
	.fact { display: flex; align-items: center; gap: var(--space-3); padding: var(--space-4); }
	.fact + .fact { border-left: 1.5px dashed var(--color-border); }
	@media (max-width: 679px) { .fact + .fact { border-left: 0; border-top: 1.5px dashed var(--color-border); } }
	.fact span:last-child { display: grid; min-width: 0; }
	.fact small { color: var(--color-text-muted); font-size: var(--text-xs); }
	.fi { width: 40px; height: 40px; border-radius: 50%; display: grid; place-items: center; flex: none; background: var(--color-primary-soft); color: var(--color-on-primary-soft); }
	.layout { display: grid; gap: var(--space-6); }
	@media (min-width: 860px) { .layout { grid-template-columns: minmax(0, 1.7fr) minmax(320px, 1fr); align-items: start; } }
	.desc p { white-space: pre-line; }
	.people, .run { list-style: none; margin: 0; padding: 0; display: grid; gap: var(--space-4); }
	.people li { display: flex; gap: var(--space-3); }
	.av { width: 40px; height: 40px; border-radius: 50%; display: grid; place-items: center; flex: none; background: var(--merah-muda); color: var(--tinta); }
	.run li { display: grid; grid-template-columns: 4.5rem 1fr; gap: var(--space-3); border-left: 3px solid var(--kuning); padding-left: var(--space-3); }
	.run time { font-family: var(--font-display); font-weight: 800; }
	.people p, .run p { margin: 2px 0 0; }
	.side { display: grid; gap: var(--space-4); align-content: start; scroll-margin-top: 90px; }
	@media (min-width: 860px) { .side { position: sticky; top: 84px; } }
	.side h2 { margin: 0; }
	.side .hint { margin: 0; }
	.war { display: grid; gap: var(--space-3); }
	.ticket { display: grid; gap: var(--space-3); padding: var(--space-4); border: 1.5px solid var(--color-text); border-left: 10px solid var(--tone); border-radius: 18px; background: var(--color-surface); box-shadow: 4px 4px 0 var(--color-text); }
	.ticket.off { box-shadow: none; border-color: var(--color-border); border-left-color: var(--color-border); }
	.t-head { display: flex; justify-content: space-between; align-items: flex-start; gap: var(--space-3); }
	.t-name { display: grid; min-width: 0; }
	.t-name small { color: var(--color-text-muted); }
	.price { font-family: var(--font-display); font-weight: var(--weight-extrabold); font-size: var(--text-lg); white-space: nowrap; }
	.status { display: flex; flex-wrap: wrap; gap: var(--space-2); margin: 0; }
	.go { width: 100%; }
	.buy :global(.sel) { width: auto; min-width: 9rem; }
	.cta { display: none; }
	@media (max-width: 859px) {
		.page { padding-bottom: 5rem; }
		.cta { position: fixed; inset: auto 0 0 0; z-index: 20; display: flex; justify-content: space-between; align-items: center; gap: var(--space-3); padding: var(--space-3) var(--space-4); background: var(--color-surface); border-top: 2px solid var(--color-text); }
		.cta span { display: grid; }
		.cta small { color: var(--color-text-muted); font-size: var(--text-xs); }
	}
</style>
