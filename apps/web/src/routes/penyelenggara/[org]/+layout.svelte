<script lang="ts">
	import { page } from '$app/state';
	import Icon from '@golan/ui/Icon.svelte';
	let { children } = $props();
	const base = $derived(`/penyelenggara/${page.params.org}`);
	const tabs = $derived([
		{ href: base, label: 'Ringkasan', icon: 'home' },
		{ href: `${base}/keuangan`, label: 'Keuangan', icon: 'wallet' },
		{ href: `${base}/mutasi`, label: 'Mutasi', icon: 'list' },
		{ href: `${base}/tim`, label: 'Tim', icon: 'users' }
	]);
	const on = (h: string) => (h === base ? page.url.pathname === base : page.url.pathname.startsWith(h));
</script>

<nav class="subnav" aria-label="Menu organisasi">
	<a class="back" href="/penyelenggara"><Icon name="arrow-left" size={16} /> Semua organisasi</a>
	<div class="tabs">
		{#each tabs as t}
			<a href={t.href} aria-current={on(t.href) ? 'page' : undefined}><Icon name={t.icon} size={16} />{t.label}</a>
		{/each}
	</div>
</nav>
{@render children()}

<style>
	.subnav { display: flex; align-items: center; justify-content: space-between; gap: var(--space-4); flex-wrap: wrap; margin-bottom: var(--space-6); }
	.tabs { display: inline-flex; gap: 4px; padding: 4px; border-radius: var(--radius-pill); background: var(--color-primary-soft); overflow-x: auto; max-width: 100%; }
	.tabs a { display: inline-flex; align-items: center; gap: 6px; min-height: 40px; padding: 0 var(--space-4); border-radius: var(--radius-pill); text-decoration: none; color: var(--color-on-primary-soft); font-weight: var(--weight-bold); font-size: var(--text-xs); white-space: nowrap; transition: background var(--duration-base), color var(--duration-base); }
	.tabs a[aria-current='page'] { background: var(--tinta); color: #fff; }
	:global(:root[data-theme='dark']) .tabs a[aria-current='page'] { background: var(--kuning); color: var(--tinta); }
</style>
