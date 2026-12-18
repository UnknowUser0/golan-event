<script lang="ts">
	import Icon from '@golan/ui/Icon.svelte';
	import Bars from '@golan/ui/Bars.svelte';
	import HBars from '@golan/ui/HBars.svelte';
	import Metric from '@golan/ui/Metric.svelte';
	import { can } from '#lib/workspaces.ts';
	let { data } = $props();
	const cards = $derived([
		{ href: '/admin/verifikasi', icon: 'users', label: 'Verifikasi menunggu', n: data.kyc, perm: 'org.verify', hint: 'Penyelenggara yang menunggu persetujuan' },
		{ href: '/admin/payout', icon: 'wallet', label: 'Pencairan menunggu', n: data.waiting, perm: 'payout.manage', hint: 'Batch yang perlu diajukan atau disetujui' },
		{ href: '/admin/moderasi', icon: 'shield', label: 'Acara disembunyikan', n: data.hidden, perm: 'moderation.manage', hint: 'Acara yang sedang ditarik dari penjualan' }
	].filter((c) => can(data.me, c.perm)));
</script>

<svelte:head><title>Dasbor admin — Golan Event</title></svelte:head>

<h1>Dasbor admin</h1>

<div class="metrics {cards.length >= 3 ? 'm3' : cards.length === 2 ? 'm2' : ''}">
	{#each cards as c (c.href)}
		<Metric href={c.href} icon={c.icon} label={c.label} value={c.n} hint={c.hint} />
	{:else}
		<p class="muted">Peran Anda belum punya izin untuk ringkasan ini. Pakai menu di samping.</p>
	{/each}
</div>

{#if can(data.me, 'audit.read')}
	<div class="split even">
		<section class="card fill"><h2>Aktivitas 14 hari terakhir</h2><Bars title="Catatan audit per hari" data={data.activity} /><p class="hint">Dari {data.entries} catatan audit terbaru.</p></section>
		<section class="card fill"><h2>Aktivitas per layanan</h2><HBars title="Catatan audit per layanan" data={data.perService} /></section>
	</div>
{/if}

<style>
	.fill { display: flex; flex-direction: column; }
	.fill :global(.hb) { flex: 1; }
	.fill h2 { font-size: var(--text-lg); }
</style>
