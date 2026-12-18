<script lang="ts">
	import Icon from '@golan/ui/Icon.svelte';
	import OrderThumb from '#lib/components/OrderThumb.svelte';
	import Bars from '@golan/ui/Bars.svelte';
	import Metric from '@golan/ui/Metric.svelte';
	import { formatDate, formatPrice, formatTime, rupiahShort, orderLabel } from '@golan/ui/format';
	let { data } = $props();
	const first = $derived((data.me?.name ?? '').split(' ')[0]);
	// Rp 1,2 jt on the axis, the full amount in the tooltip.
	const short = (n: number) => (n >= 1e6 ? `${+(n / 1e6).toFixed(1)} jt` : n >= 1e3 ? `${+(n / 1e3).toFixed(0)} rb` : String(n));
</script>

<svelte:head><title>Dasbor — Golan Event</title></svelte:head>

<header class="hi">
	<h1>Halo{first ? `, ${first}` : ''}</h1>
	<a class="btn sun" href="/cari"><Icon name="search" size={18} /> Cari acara</a>
</header>

<div class="metrics m3">
	<Metric icon="ticket" label="Tiket aktif" value={data.tickets} hint="Untuk acara yang akan datang" href="/tiket" />
	<Metric icon="wallet" label="Menunggu pembayaran" value={data.unpaid} hint="Kursi sedang ditahan" href="/keranjang" />
	<Metric icon="chart" label="Total belanja" value={rupiahShort(data.spent)} hint="Pesanan yang sudah lunas" href="/pesanan" />
</div>

<div class="split even">
	<section class="card">
		<h2>Belanja 6 bulan terakhir</h2>
		<Bars title="Belanja per bulan" data={data.months} format={short} />
	</section>

	<section class="card">
		<div class="row spread"><h2>Acara berikutnya</h2><a class="btn soft sm" href="/cari">Cari acara</a></div>
		{#each data.upcoming as t (t.id)}
			<a class="item" href="/tiket/{t.id}">
				<OrderThumb src={data.briefs[t.eventId]?.cover} id={t.eventId} size="sm" />
				<div class="grow"><strong>{t.eventTitle}</strong><p class="muted">{t.tierName} · {formatDate(t.eventStartsAt)}, {formatTime(t.eventStartsAt)}</p></div>
				<Icon name="next" size={18} />
			</a>
		{:else}
			<p class="muted">Belum ada tiket untuk acara yang akan datang. Tiketnya muncul di sini setelah dibayar.</p>
		{/each}
	</section>
</div>

<section class="card">
	<div class="row spread"><h2>Pesanan terakhir</h2><a class="btn soft sm" href="/pesanan">Semua pesanan</a></div>
	{#each data.recent as o (o.id)}
		{@const l = orderLabel(o.status)}
		<a class="item" href="/pesanan/{o.id}">
			<OrderThumb src={data.briefs[o.eventId]?.cover} id={o.eventId} size="sm" />
			<div class="grow"><strong>{o.eventTitle}</strong><p class="muted">{o.quantity}× {o.tierName}</p></div>
			<div class="end"><strong>{formatPrice(o.total?.idr)}</strong><span class="badge {l.tone}">{l.text}</span></div>
		</a>
	{:else}
		<p class="muted">Belum ada pesanan.</p>
	{/each}
</section>

<style>
	h2 { margin: 0 0 var(--space-3); font-size: var(--text-lg); }
	.spread { justify-content: space-between; align-items: center; }
	.item { display: flex; align-items: center; justify-content: space-between; gap: var(--space-4); padding-block: var(--space-3); border-top: 1px solid var(--color-border); color: inherit; text-decoration: none; }
	.item { border-top: 0; margin-top: var(--space-2); padding: var(--space-2); border: 2px solid var(--color-text); border-radius: 14px; box-shadow: 2px 3px 0 var(--color-text); }
	.item:hover { translate: -1px -2px; box-shadow: 4px 5px 0 var(--color-text); }
	.item:active { translate: 1px 1px; box-shadow: 1px 1px 0 var(--color-text); }
	.item { transition: translate var(--duration-base) var(--ease-out), box-shadow var(--duration-base) var(--ease-out); }
	.item p { margin: 0; }
	.hi { display: flex; align-items: center; justify-content: space-between; gap: var(--space-3); flex-wrap: wrap; }
	.hi h1 { margin: 0; }
	.grow { flex: 1; min-width: 0; }
	.end { display: grid; justify-items: end; gap: 2px; }
</style>
