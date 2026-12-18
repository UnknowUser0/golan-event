<script lang="ts">
	import Icon from '@golan/ui/Icon.svelte';
	import { can } from '#lib/workspaces.ts';
	let { data } = $props();
	const cards = $derived([
		{ href: '/admin/verifikasi', icon: 'users', label: 'Verifikasi menunggu', n: data.kyc, perm: 'org.verify', hint: 'Penyelenggara yang menunggu persetujuan' },
		{ href: '/admin/payout', icon: 'wallet', label: 'Pencairan menunggu', n: data.waiting, perm: 'payout.manage', hint: 'Batch yang perlu diajukan atau disetujui' },
		{ href: '/admin/moderasi', icon: 'shield', label: 'Acara disembunyikan', n: data.hidden, perm: 'moderation.manage', hint: 'Acara yang sedang ditarik dari penjualan' }
	].filter((c) => can(data.me, c.perm)));
</script>

<svelte:head><title>Dasbor admin — Golan Event</title></svelte:head>

<div class="stats">
	{#each cards as c (c.href)}
		<a class="card stat" href={c.href}>
			<span class="ic"><Icon name={c.icon} size={20} /></span>
			<strong class="display n">{c.n}</strong>
			<span class="l">{c.label}</span>
			<span class="muted">{c.hint}</span>
		</a>
	{:else}
		<p class="muted">Peran Anda belum punya izin untuk ringkasan ini. Pakai menu di samping.</p>
	{/each}
</div>

<style>
	.stats { display: grid; gap: var(--space-4); grid-template-columns: repeat(auto-fit, minmax(240px, 1fr)); }
	.stat { display: grid; gap: 4px; color: inherit; text-decoration: none; transition: translate var(--duration-base) var(--ease-out); }
	.stat:hover { translate: 0 -3px; }
	.ic { width: 40px; height: 40px; display: grid; place-items: center; border-radius: 12px; background: var(--kuning); color: var(--tinta); }
	.n { font-size: var(--text-3xl, 2.4rem); line-height: 1; margin-top: var(--space-2); }
	.l { font-weight: var(--weight-bold); }
</style>
