<script lang="ts">
	import { Centrifuge } from 'centrifuge';
	import { invalidateAll } from '$app/navigation';
	import { countdown, formatPrice, formatShort, orderLabel } from '@golan/ui/format';
	import Burst from '@golan/ui/Burst.svelte';
	import OrderThumb from '#lib/components/OrderThumb.svelte';
	let { data, form } = $props();
	const o = $derived(data.order);
	const pending = $derived(o.status === 'ORDER_STATUS_PENDING_PAYMENT');
	const label = $derived(orderLabel(o.status));

	// The server pushes the new status the moment it changes; polling stays as the
	// safety net (every 3 s alone, every 30 s while the live connection is up).
	let live = $state(false);
	$effect(() => {
		const rt = data.rt;
		if (!rt) return;
		const c = new Centrifuge(rt.url, { token: rt.token });
		const sub = c.newSubscription(rt.channel, { token: rt.subToken });
		sub.on('publication', () => invalidateAll());
		sub.on('subscribed', () => (live = true));
		sub.on('unsubscribed', () => (live = false));
		c.on('disconnected', () => (live = false));
		sub.subscribe();
		c.connect();
		return () => { c.disconnect(); live = false; };
	});

	// Tick the countdown locally and keep asking the server while unpaid, so the
	// page flips to "Lunas" on its own after the scan.
	let elapsed = $state(0);
	$effect(() => {
		if (!pending) return;
		const loadedAt = performance.now();
		elapsed = 0;
		const tick = setInterval(() => (elapsed = performance.now() - loadedAt), 1000);
		const poll = setInterval(() => document.visibilityState === 'visible' && !live && invalidateAll(), 3000);
		// even with a live connection, a slow check catches a message that never arrived
		const slow = setInterval(() => document.visibilityState === 'visible' && live && invalidateAll(), 30_000);
		return () => { clearInterval(tick); clearInterval(poll); clearInterval(slow); };
	});
	const left = $derived(Math.max(0, data.msLeft - elapsed));
	// The ring drains over the payment window (the largest time-left we have seen).
	let span = $state(1);
	$effect(() => { span = Math.max(span, data.msLeft); });
</script>

<svelte:head><title>Pesanan · Golan Event</title></svelte:head>

<section class="stack narrow">
	<header class="hero">
		<OrderThumb src={data.brief?.cover} id={o.eventId} size="lg" />
		<div class="ht">
			<span class="badge {label.tone}" role="status">{label.text}</span>
			<h1 class="display">{o.eventTitle}</h1>
			<p class="muted">{o.quantity}× {o.tierName}{#if data.brief} · {formatShort(data.brief.startsAt, data.brief.timezone)}{#if data.brief.city} · {data.brief.city}{/if}{/if}</p>
			{#if data.rt}<small class="muted live" class:on={live} aria-live="polite">{live ? 'Terhubung langsung, status berubah otomatis' : 'Menghubungkan, sementara dicek tiap beberapa detik'}</small>{/if}
		</div>
	</header>

	{#if pending}
		<div class="card stack pay">
			<h2>Scan QRIS untuk membayar</h2>
			<p class="total display">{formatPrice(o.total?.idr)}</p>
			<Burst lit={(12 * left) / span} size={380} label="Sisa waktu bayar">
				{#if data.qr}
					<div class="qr" role="img" aria-label="Kode QRIS senilai {formatPrice(o.total?.idr)}">{@html data.qr}</div>
				{:else if o.charge?.qrUrl}
					<img class="qr" src={o.charge.qrUrl} alt="Kode QRIS senilai {formatPrice(o.total?.idr)}" width="280" height="280" />
				{/if}
			</Burst>
			<p aria-live="polite">
				{#if left > 0}Bayar dalam <strong>{countdown(left)}</strong>. Kursimu kami tahan sampai waktu habis.{:else}Waktu bayar habis. Kami sedang memastikan status pembayaranmu…{/if}
			</p>
			<p class="hint">Buka aplikasi bank atau e-wallet apa pun, pilih Scan/QRIS, lalu arahkan ke kode ini. Halaman ini berubah sendiri setelah pembayaran masuk.</p>
			<form method="POST" action="?/cancel">
				<button class="btn ghost">Batalkan pesanan</button>
			</form>
		</div>
	{:else if o.status === 'ORDER_STATUS_ISSUED'}
		<div class="card stack">
			<p class="alert ok">Beres! Tiketmu sudah terbit.</p>
			<a class="btn big" href="/tiket">Lihat tiket saya</a>
		</div>
	{:else if o.status === 'ORDER_STATUS_REFUND_PENDING' || o.status === 'ORDER_STATUS_REFUNDED'}
		<p class="card">Pembayaranmu masuk setelah kuota habis, jadi dananya kami kembalikan ke metode pembayaran yang kamu pakai. Tidak ada yang perlu kamu lakukan.</p>
	{:else}
		<p class="card">Pesanan ini tidak aktif lagi. Kalau masih ingin, kamu bisa pesan ulang dari halaman acara.</p>
	{/if}

	<dl class="card summary">
		<dt>Harga</dt><dd>{o.quantity} × {formatPrice(o.unitPrice?.idr)}</dd>
		{#if Number(o.discount?.idr ?? 0) > 0}<dt>Promo {o.promoCode}</dt><dd>− {formatPrice(o.discount?.idr)}</dd>{/if}
		<dt>Total</dt><dd><strong>{formatPrice(o.total?.idr)}</strong></dd>
		<dt>No. pesanan</dt><dd class="mono">{o.id}</dd>
	</dl>
</section>

<style>
	.narrow { display: contents; max-width: 32rem; margin-inline: auto; gap: var(--space-4); }
	.hero { display: grid; gap: var(--space-3); margin-bottom: var(--space-4); }
	.hero h1 { margin: var(--space-2) 0 var(--space-1); }
	.ht p { margin: 0; }
	.live { display: block; margin-top: var(--space-2); }
	.live.on { color: var(--color-ok-text); }
	.pay { text-align: center; }
	.total { font-size: var(--text-xl); font-weight: var(--weight-extrabold); margin: 0; }
	.qr { width: 100%; margin-inline: auto; background: #fff; border-radius: var(--radius-sm); overflow: hidden; }
	.qr :global(svg) { display: block; width: 100%; height: auto; }
	.summary { border-style: dashed; display: grid; grid-template-columns: auto 1fr; gap: var(--space-2) var(--space-4); margin: 0; }
	.summary dd { margin: 0; text-align: right; }
	.mono { font-family: ui-monospace, monospace; font-size: var(--text-xs); word-break: break-all; }
</style>
