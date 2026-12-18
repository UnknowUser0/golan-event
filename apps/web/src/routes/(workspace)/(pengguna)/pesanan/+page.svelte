<script lang="ts">
	import Metric from '@golan/ui/Metric.svelte';
	import OrderThumb from '#lib/components/OrderThumb.svelte';
	import Pager from '@golan/ui/Pager.svelte';
	import { formatPrice, formatShort, orderLabel, rupiahShort } from '@golan/ui/format';
	let { data } = $props();
	const paid = $derived(data.orders.filter((o) => o.status === 'ORDER_STATUS_ISSUED'));
	const waiting = $derived(data.orders.filter((o) => o.status === 'ORDER_STATUS_PENDING_PAYMENT').length);
	const spent = $derived(paid.reduce((n, o) => n + Number(o.total?.idr ?? 0), 0));
	// Only this page of orders is loaded, so say so instead of showing a total that is too low.
	const partial = $derived(!!data.next || !!data.page);
</script>

<svelte:head><title>Pesanan saya · Golan Event</title></svelte:head>

<h1>Pesanan saya</h1>

<div class="metrics m3">
	<Metric icon="wallet" label="Total belanja" value={rupiahShort(spent)} hint={partial ? 'Dari pesanan di halaman ini' : 'Pesanan yang sudah lunas'} />
	<Metric icon="ticket" label="Pesanan lunas" value={paid.length} hint={partial ? 'Di halaman ini' : 'Tiket sudah terbit'} />
	<Metric icon="cart" label="Menunggu pembayaran" value={waiting} hint="Selesaikan di keranjang" href="/keranjang" />
</div>

<section class="sec">
	<h2>Semua pesanan</h2>
	<div class="list">
		{#each data.orders as o (o.id)}
			{@const l = orderLabel(o.status)}
			{@const b = data.briefs[o.eventId]}
			<a class="line" href="/pesanan/{o.id}">
				<OrderThumb src={b?.cover} id={o.eventId} size="sm" />
				<div class="info">
					<strong class="display">{o.eventTitle}</strong>
					<p class="muted">{o.quantity}× {o.tierName} · {formatShort(o.createdAt)}</p>
				</div>
				<div class="end">
					<strong>{formatPrice(o.total?.idr)}</strong>
					<span class="badge {l.tone}">{l.text}</span>
				</div>
			</a>
		{:else}
			<p class="muted">Belum ada pesanan. <a href="/cari">Cari acara seru</a>.</p>
		{/each}
	</div>
	<Pager next={data.next} nextHref={(t) => `?page=${encodeURIComponent(t)}`} firstHref={data.page ? '?' : undefined} label="Halaman pesanan" />
</section>

<style>
	.sec { margin-top: var(--space-6); }
	h2 { font-size: var(--text-lg); margin: 0 0 var(--space-3); }
	.list { display: grid; gap: var(--space-3); padding: 0 4px 4px 0; }
	.line {
		display: grid; grid-template-columns: auto minmax(0, 1fr) auto; gap: var(--space-4); align-items: center; padding: var(--space-3);
		color: inherit; text-decoration: none; background: var(--color-surface); border: 2px solid var(--color-text); border-radius: 16px; box-shadow: 3px 4px 0 var(--color-text);
		transition: translate var(--duration-base) var(--ease-out), box-shadow var(--duration-base) var(--ease-out);
	}
	.line:hover, .line:focus-visible { translate: -2px -2px; box-shadow: 5px 6px 0 var(--color-text); }
	.line:active { translate: 2px 2px; box-shadow: 1px 2px 0 var(--color-text); }
	.info { min-width: 0; display: grid; gap: 2px; }
	.info strong { overflow-wrap: anywhere; line-height: 1.2; }
	.info p { margin: 0; font-size: var(--text-sm); }
	.end { display: grid; justify-items: end; gap: var(--space-1); }
</style>
