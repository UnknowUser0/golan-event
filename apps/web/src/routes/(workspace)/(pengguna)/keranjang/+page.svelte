<script lang="ts">
	import { enhance } from '$app/forms';
	import { countdown, formatPrice } from '@golan/ui/format';
	let { data, form } = $props();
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
</script>

<svelte:head><title>Keranjang · Golan Event</title></svelte:head>

<h1>Keranjang</h1>
{#if form?.error}<p class="alert error" role="alert">{form.error}</p>{/if}
{#if form?.ok}<p class="alert ok" role="status">{form.ok}</p>{/if}

<section class="stack">
	{#each active as o (o.id)}
		<div class="card row item">
			<div>
				<strong>{o.eventTitle}</strong>
				<p class="muted">{o.quantity}× {o.tierName}</p>
				<p class="hold">Kursi ditahan <strong>{countdown(left(o))}</strong> lagi</p>
			</div>
			<div class="end">
				<strong>{formatPrice(o.total?.idr)}</strong>
				<div class="row">
					<form method="POST" action="?/cancel" use:enhance><input type="hidden" name="id" value={o.id} /><button class="btn soft">Batalkan</button></form>
					<a class="btn" href="/pesanan/{o.id}">Bayar</a>
				</div>
			</div>
		</div>
	{:else}
		<div class="card">
			<h2>Keranjang kosong</h2>
			<p class="muted">Pesanan yang belum dibayar muncul di sini sampai waktunya habis.</p>
			<a class="btn" href="/cari">Cari acara</a>
		</div>
	{/each}
	{#if active.length > 1}<p class="sum">Total {active.length} pesanan: <strong>{formatPrice(sum)}</strong>. Setiap pesanan dibayar sendiri-sendiri.</p>{/if}
</section>

{#if expired.length}
	<section class="stack gap">
		<h2>Kedaluwarsa</h2>
		<p class="muted">Waktu bayarnya habis dan kursinya dilepas. Pesan lagi kalau masih tersedia.</p>
		{#each expired as o (o.id)}
			<div class="card row item gone">
				<div>
					<strong>{o.eventTitle}</strong>
					<p class="muted">{o.quantity}× {o.tierName} · {formatPrice(o.total?.idr)}</p>
				</div>
				<a class="btn soft" href="/acara/{o.eventId}">Pesan lagi</a>
			</div>
		{/each}
	</section>
{/if}

<style>
	.stack { display: grid; gap: var(--space-3); }
	.gap { margin-top: var(--space-8); }
	.item { justify-content: space-between; align-items: center; flex-wrap: wrap; gap: var(--space-3); }
	.item p { margin: 0; }
	.end { display: grid; justify-items: end; gap: var(--space-2); }
	.end .row { gap: var(--space-2); }
	.hold strong { font-variant-numeric: tabular-nums; }
	.gone { opacity: 0.75; }
	.sum { margin: 0; text-align: right; }
</style>
