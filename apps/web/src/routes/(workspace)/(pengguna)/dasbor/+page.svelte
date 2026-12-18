<script lang="ts">
	import Icon from '@golan/ui/Icon.svelte';
	import { formatDate, formatTime } from '@golan/ui/format';
	let { data } = $props();
	const first = $derived((data.me?.name ?? '').split(' ')[0]);
</script>

<svelte:head><title>Dasbor — Golan Event</title></svelte:head>

<h1>Halo{first ? `, ${first}` : ''}</h1>

<div class="stats">
	<a class="card stat" href="/tiket"><span class="ic"><Icon name="ticket" size={20} /></span><strong class="display n">{data.tickets}</strong><span class="l">Tiket aktif</span></a>
	<a class="card stat" href="/pesanan"><span class="ic"><Icon name="wallet" size={20} /></span><strong class="display n">{data.unpaid}</strong><span class="l">Menunggu pembayaran</span></a>
	<a class="card stat" href="/pesanan"><span class="ic"><Icon name="list" size={20} /></span><strong class="display n">{data.orders}</strong><span class="l">Semua pesanan</span></a>
</div>

<section class="card">
	<div class="row spread"><h2>Acara berikutnya</h2><a class="btn soft sm" href="/cari">Cari acara</a></div>
	{#each data.upcoming as t (t.id)}
		<a class="item" href="/tiket/{t.id}">
			<div><strong>{t.eventTitle}</strong><p class="muted">{t.tierName} · {formatDate(t.eventStartsAt)}, {formatTime(t.eventStartsAt)}</p></div>
			<Icon name="arrow-right" size={18} />
		</a>
	{:else}
		<p class="muted">Belum ada tiket untuk acara yang akan datang. Cari acara yang kamu suka, tiketnya muncul di sini setelah dibayar.</p>
	{/each}
</section>

<style>
	.stats { display: grid; gap: var(--space-4); grid-template-columns: repeat(auto-fit, minmax(200px, 1fr)); margin-block: var(--space-4); }
	.stat { display: grid; gap: 4px; color: inherit; text-decoration: none; transition: translate var(--duration-base) var(--ease-out); }
	.stat:hover { translate: 0 -3px; }
	.ic { width: 40px; height: 40px; display: grid; place-items: center; border-radius: 12px; background: var(--kuning); color: var(--tinta); }
	.n { font-size: 2.4rem; line-height: 1; margin-top: var(--space-2); }
	.l { font-weight: var(--weight-bold); }
	.item { display: flex; align-items: center; justify-content: space-between; gap: var(--space-4); padding-block: var(--space-3); border-top: 1px solid var(--color-border); color: inherit; text-decoration: none; }
	.item:hover strong { text-decoration: underline; }
	.item p { margin: 0; }
</style>
