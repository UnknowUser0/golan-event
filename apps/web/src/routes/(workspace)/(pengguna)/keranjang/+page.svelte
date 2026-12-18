<script lang="ts">
	import { enhance } from '$app/forms';
	import Icon from '@golan/ui/Icon.svelte';
	import OrderThumb from '#lib/components/OrderThumb.svelte';
	import { countdown, formatPrice, formatShort } from '@golan/ui/format';
	let { data } = $props();
	// Count down from the server's clock, not the device's.
	// svelte-ignore state_referenced_locally
	let offset = data.serverTime - Date.now();
	let now = $state(Date.now() + offset);
	$effect(() => {
		const t = setInterval(() => (now = Date.now() + offset), 1000);
		return () => clearInterval(t);
	});
	const left = (o: { expiresAt?: string }) => Date.parse(o.expiresAt ?? '') - now;
	const active = $derived(data.orders.filter((o) => o.status === 'ORDER_STATUS_PENDING_PAYMENT' && left(o) > 0));
	// Unpaid and out of time, even if the server has not marked it expired yet.
	const expired = $derived(data.orders.filter((o) => !active.includes(o)));
	const sum = $derived(active.reduce((n, o) => n + Number(o.total?.idr ?? 0), 0));
	const urgent = (o: { expiresAt?: string }) => left(o) < 120_000;
</script>

<svelte:head><title>Keranjang · Golan Event</title></svelte:head>

<h1>Keranjang</h1>

{#if active.length}
	<div class="q"><div class="layout">
		<section class="list" aria-label="Menunggu pembayaran">
			{#each active as o (o.id)}
				{@const b = data.briefs[o.eventId]}
				<article class="line">
					<a class="pic" href="/pesanan/{o.id}" tabindex="-1" aria-hidden="true"><OrderThumb src={b?.cover} id={o.eventId} /></a>
					<div class="info">
						<h2 class="display"><a href="/pesanan/{o.id}">{o.eventTitle}</a></h2>
						<p class="meta"><span class="tier">{o.quantity}× {o.tierName}</span></p>
						{#if b}<p class="meta"><Icon name="calendar" size={15} /> {formatShort(b.startsAt, b.timezone)}{#if b.city} · {b.city}{/if}</p>{/if}
						<p class="hold" class:urgent={urgent(o)}><Icon name="clock" size={15} /> Kursi ditahan <strong>{countdown(left(o))}</strong></p>
					</div>
					<div class="end">
						<strong class="price display">{formatPrice(o.total?.idr)}</strong>
						<div class="acts">
							<form method="POST" action="?/cancel" use:enhance><input type="hidden" name="id" value={o.id} /><button class="btn soft">Batalkan</button></form>
							<a class="btn sun" href="/pesanan/{o.id}">Bayar</a>
						</div>
					</div>
				</article>
			{/each}
		</section>
		<aside class="card sum">
			<h2>Ringkasan</h2>
			<dl>
				<dt>Pesanan</dt><dd>{active.length}</dd>
				<dt>Waktu tersisa</dt><dd class="hold" class:urgent={urgent({ expiresAt: new Date(now + Math.min(...active.map(left))).toISOString() })}><strong>{countdown(Math.min(...active.map(left)))}</strong></dd>
			</dl>
			<p class="total"><span>Total</span><strong class="display">{formatPrice(sum)}</strong></p>
			<p class="hint">Setiap pesanan dibayar sendiri-sendiri. Kursi dilepas saat waktunya habis.</p>
		</aside>
	</div></div>
{:else}
	<section class="card empty">
		<Icon name="cart" size={32} />
		<h2>Keranjang kosong</h2>
		<p class="muted">Pesanan yang belum dibayar muncul di sini sampai waktunya habis.</p>
		<a class="btn" href="/cari">Cari acara</a>
	</section>
{/if}

{#if expired.length}
	<section class="sec">
		<h2>Kedaluwarsa</h2>
		<p class="muted">Waktu bayarnya habis dan kursinya dilepas. Pesan lagi kalau masih tersedia.</p>
		<div class="list q">
			{#each expired as o (o.id)}
				{@const b = data.briefs[o.eventId]}
				<article class="line gone">
					<span class="pic"><OrderThumb src={b?.cover} id={o.eventId} size="sm" /></span>
					<div class="info">
						<h2 class="display">{o.eventTitle}</h2>
						<p class="meta">{o.quantity}× {o.tierName} · {formatPrice(o.total?.idr)}</p>
					</div>
					<a class="btn soft" href="/acara/{o.eventId}">Pesan lagi</a>
				</article>
			{/each}
		</div>
	</section>
{/if}

<style>
	h2 { font-size: var(--text-lg); margin: 0; }
	.q { container-type: inline-size; }
	.layout { display: grid; gap: var(--space-5, 1.5rem); margin-top: var(--space-4); align-items: start; }
	@container (min-width: 52rem) { .layout { grid-template-columns: minmax(0, 1fr) 19rem; } .sum { position: sticky; top: var(--space-4); } }
	.list { display: grid; gap: var(--space-4); padding: 0 5px 5px 0; }
	.line {
		display: grid; grid-template-columns: auto minmax(0, 1fr) auto; gap: var(--space-4); align-items: center; padding: var(--space-3);
		background: var(--color-surface); border: 2px solid var(--color-text); border-radius: 18px; box-shadow: 4px 5px 0 var(--color-text);
	}
	.pic { display: block; }
	.info { display: grid; gap: 3px; min-width: 0; }
	.info h2 { font-size: 1.15rem; line-height: 1.2; }
	.info h2 a { color: inherit; text-decoration: none; }
	.info h2 a:hover { text-decoration: underline; }
	.meta { margin: 0; display: flex; align-items: center; gap: var(--space-2); font-size: var(--text-sm); color: var(--color-text-muted); }
	.tier { padding: 1px 10px; border-radius: 999px; background: var(--kuning); color: var(--tinta); font-weight: var(--weight-extrabold); font-size: var(--text-xs); }
	.hold { margin: var(--space-1) 0 0; display: inline-flex; align-items: center; gap: var(--space-2); justify-self: start; padding: 3px 12px; border-radius: 999px; background: var(--color-primary-soft); font-size: var(--text-sm); }
	.hold strong { font-variant-numeric: tabular-nums; }
	.hold.urgent { background: var(--merah-muda); color: var(--tinta); }
	dd.hold { padding: 0; background: none; }
	.end { display: grid; justify-items: end; gap: var(--space-2); }
	.price { font-size: 1.35rem; }
	.acts { display: flex; gap: var(--space-2); }
	.gone { opacity: 0.7; box-shadow: none; border-color: var(--color-border); }
	.gone .pic { filter: grayscale(1); }
	.sec { margin-top: var(--space-8); display: grid; gap: var(--space-2); }
	.sec .list { margin-top: var(--space-2); }
	dl { display: grid; grid-template-columns: 1fr auto; gap: var(--space-2) var(--space-4); margin: var(--space-3) 0; }
	dt { color: var(--color-text-muted); }
	dd { margin: 0; text-align: right; }
	.total { display: flex; justify-content: space-between; align-items: baseline; padding-top: var(--space-3); border-top: 2px dashed var(--color-text); margin: 0 0 var(--space-3); }
	.total strong { font-size: 1.5rem; }
	.empty { display: grid; justify-items: center; gap: var(--space-3); text-align: center; padding: var(--space-8) var(--space-4); margin-top: var(--space-4); }
	.empty p { margin: 0; }
	@container (max-width: 40rem) {
		.line { grid-template-columns: auto minmax(0, 1fr); }
		.end { grid-column: 1 / -1; grid-template-columns: 1fr auto; align-items: center; justify-items: start; }
		.acts { justify-self: end; }
	}
</style>
