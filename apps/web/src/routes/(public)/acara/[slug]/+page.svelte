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
	import { eventDays } from '#lib/days.ts';
	const tones = ['biru', 'pink', 'sun', 'oranye'];
	let { data, form } = $props();
	const ev = $derived(data.ev);
	const tz = $derived(ev.timezone || 'Asia/Jakarta');
	let busy = $state(false);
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
			availability: data.left[t.id] === 0 ? 'https://schema.org/SoldOut' : 'https://schema.org/InStock',
			validFrom: t.saleStartsAt || undefined
		}))
	});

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

<!-- Preview card and Google rich result for this one event. -->
<Seo
	title="{ev.title} — Golan Event"
	description={ev.summary || `${ev.title}, ${formatDate(ev.startsAt, tz)}. Beli tiket di Golan Event.`}
	image={data.cover || placeholderCover(ev.category, ev.id)}
	path="/acara/{ev.slug}"
	noindex={ev.status !== 'EVENT_STATUS_PUBLISHED'}
	jsonLd={ev.status === 'EVENT_STATUS_PUBLISHED' ? [eventLd] : []}
/>

<article class="stack">
	{#if ev.status === 'EVENT_STATUS_DRAFT'}<p class="alert ok">Draf: hanya tim penyelenggara yang bisa melihat halaman ini.</p>{/if}
	{#if ev.status === 'EVENT_STATUS_CANCELLED'}<p class="alert error">Acara ini dibatalkan.</p>{/if}
	<header class="hero-block head-hero" class:has-cover={data.cover}>
		{#if data.cover}
			<img class="cover" src={data.cover} alt="" width="1600" height="900" />
		{:else}
			<img class="cover" src={placeholderCover(ev.category, ev.id)} alt="" width="1600" height="900" />
			<div class="art parallax" aria-hidden="true"><Logo size={240} word={false} /></div>
		{/if}
		<div class="title">
			<a class="chip org" href="/o/{data.org.id}">{data.org.name}</a>
			<h1><Words text={ev.title} /></h1>
			<p class="muted">{ev.summary}</p>
			<form method="POST" action={data.saved ? '?/hapus' : '?/simpan'} use:enhance>
				<input type="hidden" name="eventId" value={ev.id} />
				<button class="btn ghost save" aria-pressed={data.saved}><Icon name="star" size={18} /> {data.saved ? 'Tersimpan' : 'Simpan acara'}</button>
			</form>
			{#if form?.saveError}<p class="alert error" role="alert">{form.saveError}</p>{/if}
		</div>
	</header>

	<div class="layout">
		<div class="stack">
			<section class="card" use:reveal>
				<h2>Waktu dan tempat</h2>
				<p class="fact"><span class="fi"><Icon name="calendar" size={20} /></span><span>{formatDate(ev.startsAt, tz)}{#if days > 1} sampai {formatDate(ev.endsAt, tz)}{/if}</span></p>
				<p class="fact"><span class="fi"><Icon name="clock" size={20} /></span><span>{formatTime(ev.startsAt, tz)} – {formatTime(ev.endsAt, tz)}</span></p>
				{#if ev.venue?.onlineUrl}
					<p class="fact"><span class="fi"><Icon name="smartphone" size={20} /></span><span>Online. Tautan dikirim bersama tiket.</span></p>
				{:else}
					<p class="fact"><span class="fi"><Icon name="pin" size={20} /></span><span><strong>{ev.venue?.name}</strong><br />{ev.venue?.address}<br />{ev.venue?.city}</span></p>
				{/if}
			</section>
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
			{#if ev.description}
				<section class="card desc" use:reveal>
					<h2>Tentang acara</h2>
					<p>{ev.description}</p>
				</section>
			{/if}
		</div>

		<aside class="card side" aria-labelledby="tiket">
			<h2 id="tiket">Tiket</h2>
			{#if ev.waitingRoom}
				<p class="hint">{ev.lottery ? 'Acara ini ramai peminat. Yang masuk ruang tunggu sebelum penjualan dibuka diundi urutannya, jadi tidak perlu berebut detik pertama.' : 'Acara ini ramai peminat. Antreannya siapa cepat dia dapat: urutanmu sesuai waktu masuk ruang tunggu.'}</p>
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
					<p class="status"><span class="badge {s.open ? 'good' : 'urgent'}">{s.label}</span>{#if t.day} <span class="badge">Hanya hari ke-{t.day}</span>{:else if days > 1} <span class="badge">Semua hari</span>{/if}</p>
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
	.head-hero .art { position: absolute; right: -60px; top: -50px; color: #fff; pointer-events: none; z-index: 1; opacity: 0.95; }
	.cover { position: absolute; inset: 0; width: 100%; height: 100%; object-fit: cover; opacity: 0.5; }
	.head-hero::after { content: ''; position: absolute; inset: 0; background: linear-gradient(0deg, rgb(14 19 48 / 0.92), rgb(14 19 48 / 0.2) 70%); }
	.title { z-index: 1; }
	.title { position: relative; padding: var(--space-8) var(--space-6) var(--space-6); max-width: 46rem; }
	.save { margin-top: var(--space-3); color: var(--color-on-hero); border-color: rgb(255 255 255 / 0.6); }
	.title h1 { color: var(--color-on-hero); font-size: clamp(1.9rem, 6vw, 3rem); }
	.people, .run { list-style: none; margin: 0; padding: 0; display: grid; gap: var(--space-4); }
	.people li { display: flex; gap: var(--space-3); }
	.av { width: 40px; height: 40px; border-radius: 50%; display: grid; place-items: center; flex: none; background: var(--merah-muda); color: var(--tinta); }
	.run li { display: grid; grid-template-columns: 4.5rem 1fr; gap: var(--space-3); border-left: 3px solid var(--kuning); padding-left: var(--space-3); }
	.run time { font-family: var(--font-display); font-weight: 800; }
	.people p, .run p { margin: 2px 0 0; }
	.fact { display: flex; gap: var(--space-3); align-items: flex-start; }
	.fi { width: 40px; height: 40px; border-radius: 50%; display: grid; place-items: center; flex: none; background: var(--color-primary-soft); color: var(--color-on-primary-soft); }
	.side { position: sticky; top: 84px; }
	a.org { text-decoration: none; }
	.org { background: var(--kuning); color: var(--tinta); border: 0; margin-bottom: var(--space-3); }
	.go { width: 100%; margin-bottom: var(--space-4); }
	.status { margin: var(--space-1) 0 0 var(--space-4); }
	.pill.off { background: var(--color-primary-soft); color: var(--color-on-primary-soft); }
	.layout { display: grid; gap: var(--space-4); }
	@media (min-width: 860px) { .layout { grid-template-columns: 2fr 1fr; align-items: start; } }
	.tier { padding-block: var(--space-2); }
	.buy { margin-top: var(--space-2); }
	.buy :global(.sel) { width: auto; min-width: 9rem; }
	.desc p { white-space: pre-line; }
</style>
