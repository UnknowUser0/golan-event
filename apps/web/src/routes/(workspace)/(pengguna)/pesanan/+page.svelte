<script lang="ts">
	import { formatPrice, formatShort, orderLabel } from '@golan/ui/format';
	let { data } = $props();
</script>

<svelte:head><title>Pesanan saya · Golan Event</title></svelte:head>

<section class="stack">
	<h1>Pesanan saya</h1>
	{#each data.orders as o (o.id)}
		{@const l = orderLabel(o.status)}
		<a class="card row item" href="/pesanan/{o.id}">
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
		<p class="muted">Belum ada pesanan. <a href="/">Cari acara seru</a>.</p>
	{/each}
</section>

<style>
	.item { justify-content: space-between; text-decoration: none; color: inherit; }
	.item p { margin: 0; }
	.end { display: grid; justify-items: end; gap: var(--space-1); }
</style>
