<script lang="ts">
	import Metric from '@golan/ui/Metric.svelte';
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

<section class="card">
	<h2>Semua pesanan</h2>
	{#each data.orders as o (o.id)}
		{@const l = orderLabel(o.status)}
		<a class="row item" href="/pesanan/{o.id}">
			<div>
				<strong>{o.eventTitle}</strong>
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
	<Pager next={data.next} nextHref={(t) => `?page=${encodeURIComponent(t)}`} firstHref={data.page ? '?' : undefined} label="Halaman pesanan" />
</section>

<style>
	h2 { font-size: var(--text-lg); margin: 0 0 var(--space-2); }
	.item { justify-content: space-between; text-decoration: none; color: inherit; padding-block: var(--space-3); border-top: 1px solid var(--color-border); }
	.item:hover strong:first-child { text-decoration: underline; }
	.item p { margin: 0; }
	.end { display: grid; justify-items: end; gap: var(--space-1); }
</style>
