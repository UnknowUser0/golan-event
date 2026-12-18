<script lang="ts">
	import Select from '@golan/ui/Select.svelte';
	import { enhance } from '$app/forms';
	import { invalidateAll } from '$app/navigation';
	import { Centrifuge } from 'centrifuge';
	import { countdown, formatDate, formatPrice, formatTime } from '@golan/ui/format';
	import Burst from '@golan/ui/Burst.svelte';
	import Icon from '@golan/ui/Icon.svelte';
	const tones = ['biru', 'pink', 'sun', 'oranye'];
	let { data, form } = $props();
	const ev = $derived(data.ev);
	const st = $derived(data.status);
	const tz = $derived(ev.timezone || 'Asia/Jakarta');
	let busy = $state(false);

	// Countdowns run on server time: the offset is measured when the page
	// loads, so a phone with a wrong clock still sees the right moment.
	let offset = $state(0);
	let now = $state(Date.now());
	$effect(() => {
		offset = Date.parse(st.serverTime) - Date.now();
	});

	// Live progress from Centrifugo; polling below is the fallback.
	let admittedLive = $state<number | null>(null);
	const position = $derived(Number(st.position ?? 0));
	const admitted = $derived(Math.max(admittedLive ?? 0, Number(st.admitted ?? 0)));
	const ahead = $derived(Math.max(0, position - 1 - admitted));
	const opensIn = $derived(st.opensAt ? Date.parse(st.opensAt) - (now + offset) : 0);
	// Bars light as the line moves: the share of people already let in ahead of me.
	const lit = $derived(position > 1 ? (12 * Math.min(admitted, position - 1)) / (position - 1) : 12);
	const tokenLeft = $derived(st.admissionExpiresAt ? Date.parse(st.admissionExpiresAt) - (now + offset) : 0);

	$effect(() => {
		const tick = setInterval(() => (now = Date.now()), 1000);
		return () => clearInterval(tick);
	});

	$effect(() => {
		if (!st.realtimeToken || !st.realtimeChannel) return;
		if (st.state !== 'QUEUE_STATE_WAITING' && st.state !== 'QUEUE_STATE_WAITING_FOR_OPEN') return;
		const c = new Centrifuge(data.realtimeUrl, { token: st.realtimeToken });
		const sub = c.newSubscription(st.realtimeChannel);
		sub.on('publication', (ctx) => {
			if (ctx.data?.type === 'queue') admittedLive = Number(ctx.data.admitted);
		});
		sub.subscribe();
		c.connect();
		return () => c.disconnect();
	});

	// Ask the server again: every ~15 s while waiting, right when the live
	// counter says it's our turn, and when sales open. Random jitter spreads
	// 50,000 browsers over a few seconds instead of one instant.
	let refreshing = false;
	async function refresh() {
		if (refreshing) return;
		refreshing = true;
		await invalidateAll();
		refreshing = false;
	}
	$effect(() => {
		if (st.state !== 'QUEUE_STATE_WAITING' && st.state !== 'QUEUE_STATE_WAITING_FOR_OPEN') return;
		const t = setInterval(() => document.visibilityState === 'visible' && refresh(), 12_000 + Math.random() * 6_000);
		return () => clearInterval(t);
	});
	$effect(() => {
		if (st.state === 'QUEUE_STATE_WAITING' && admittedLive !== null && ahead === 0) {
			const t = setTimeout(refresh, Math.random() * 1_500);
			return () => clearTimeout(t);
		}
	});
	$effect(() => {
		if (st.state === 'QUEUE_STATE_WAITING_FOR_OPEN' && opensIn <= 0) {
			const t = setTimeout(refresh, 1_000 + Math.random() * 3_000);
			return () => clearTimeout(t);
		}
	});

	const maxQty = (t: { id: string; perAccountLimit: number }) => Math.max(1, Math.min(t.perAccountLimit || 10, 10, data.left[t.id] ?? 10));
</script>

<svelte:head>
	<title>Ruang tunggu: {ev.title} — Golan Event</title>
	{#if st.state === 'QUEUE_STATE_NOT_JOINED' || st.state === 'QUEUE_STATE_EXPIRED'}
		<script src="https://challenges.cloudflare.com/turnstile/v0/api.js" async defer></script>
	{/if}
</svelte:head>

<article class="stack narrow">
	<header>
		<p class="muted"><a class="back" href="/acara/{ev.slug || ev.id}"><Icon name="arrow-left" size={16} /> {ev.title}</a></p>
		<h1>Ruang tunggu</h1>
	</header>

	{#if form?.error && !form.tierId}<p class="alert error" role="alert">{form.error}</p>{/if}

	<section class="card stack" aria-live="polite">
		{#if st.state === 'QUEUE_STATE_NOT_JOINED' || st.state === 'QUEUE_STATE_EXPIRED'}
			{#if st.state === 'QUEUE_STATE_EXPIRED'}
				<p class="alert error">Waktu belimu sudah habis. Kamu bisa antre lagi dari belakang.</p>
			{/if}
			<p>{ev.lottery ? 'Acara ini ramai peminat. Semua yang masuk sebelum penjualan dibuka diundi urutannya secara acak, jadi tidak perlu berebut detik pertama.' : 'Acara ini ramai peminat. Antreannya siapa cepat dia dapat: urutanmu sesuai waktu kamu masuk.'}</p>
			<form method="POST" action="?/masuk" class="stack" use:enhance={() => { busy = true; return async ({ update }) => { await update(); busy = false; }; }}>
				<div class="cf-turnstile" data-sitekey={data.siteKey} data-language="id"></div>
				<button class="btn" disabled={busy}>Masuk antrean</button>
			</form>
		{:else if st.state === 'QUEUE_STATE_WAITING_FOR_OPEN'}
			<p class="badge good">Kamu sudah di ruang tunggu</p>
			<Burst lit={0} size={260} label="Menunggu penjualan dibuka"><span class="big">{opensIn > 0 ? countdown(opensIn) : ev.lottery ? 'Mengundi…' : 'Membuka…'}</span><span class="muted">sampai dibuka</span></Burst>
			<p>Penjualan dibuka {formatDate(st.opensAt!, tz)}, {formatTime(st.opensAt!, tz)}. {ev.lottery ? 'Urutanmu diundi saat itu.' : 'Urutanmu sesuai waktu kamu masuk.'} Biarkan halaman ini terbuka.</p>
			<p class="hint">{st.total} orang sudah menunggu.</p>
		{:else if st.state === 'QUEUE_STATE_WAITING'}
			<Burst {lit} size={320} label="Kemajuan antrean: {ahead} orang di depanmu">
				<span class="muted">Nomor antreanmu</span>
				<span class="big">{position.toLocaleString('id-ID')}</span>
			</Burst>
			<p class="center">{ahead === 0 ? 'Giliranmu sebentar lagi…' : `${ahead.toLocaleString('id-ID')} orang di depanmu.`}</p>
			<p class="hint center">Jangan muat ulang atau buka tab baru: tempatmu tetap sama dan halaman ini diperbarui sendiri.</p>
		{:else if st.state === 'QUEUE_STATE_ADMITTED'}
			<Burst lit={12} size={200} label="Giliranmu"><span class="big">{countdown(Math.max(0, tokenLeft))}</span><span class="muted">untuk memilih</span></Burst>
			<p class="center"><span class="badge good">Giliranmu!</span><br />Pilih tiketmu dalam <strong>{countdown(Math.max(0, tokenLeft))}</strong>. Setelah itu giliran pindah ke antrean berikutnya.</p>
		{/if}
	</section>

	{#if st.state === 'QUEUE_STATE_ADMITTED'}
		<section class="card stack" aria-labelledby="tiket">
			<h2 id="tiket">Tiket</h2>
			{#each ev.tiers ?? [] as t, i (t.id)}
				<div class="tier">
					<div class="pill {tones[i % 4]}">
						<span>{t.name}</span>
						<span class="price">{formatPrice(t.price?.idr)}</span>
					</div>
					{#if data.left[t.id] === 0}
						<p class="muted">Habis</p>
					{:else}
						<form method="POST" action="?/beli" use:enhance={() => { busy = true; return async ({ update }) => { await update(); busy = false; }; }}>
							<input type="hidden" name="tierId" value={t.id} />
							<input type="hidden" name="key" value={data.buyKey} />
							<div class="row buy">
								<label class="sr-only" for="qty-{t.id}">Jumlah tiket {t.name}</label>
								<Select id="qty-{t.id}" name="quantity" value="1" label="Jumlah tiket {t.name}" options={Array.from({ length: maxQty(t) }, (_, i) => ({ value: String(i + 1), label: `${i + 1} tiket` }))} />
								<button class="btn" disabled={busy || tokenLeft <= 0}>Beli</button>
							</div>
							{#if form?.error && form.tierId === t.id}<p class="alert error" role="alert">{form.error}</p>{/if}
						</form>
					{/if}
				</div>
			{/each}
		</section>
	{/if}
</article>

<style>
	.narrow { max-width: 36rem; margin-inline: auto; }
	.big { font-family: var(--font-display); font-size: 15cqw; line-height: 1; font-weight: 800; letter-spacing: -0.03em; font-variant-numeric: tabular-nums; }
	.center { text-align: center; }
	section[aria-live] { text-align: center; justify-items: center; }
	.tier { padding-block: var(--space-2); }
	.tier .buy { padding-inline: var(--space-2); }
	.buy { margin-top: var(--space-2); }
	.buy :global(.sel) { width: auto; min-width: 9rem; }
</style>
