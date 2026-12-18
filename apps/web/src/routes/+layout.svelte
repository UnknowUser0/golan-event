<script lang="ts">
	import '../app.css';
	import { onMount } from 'svelte';
	import { onNavigate } from '$app/navigation';
	import { page } from '$app/state';
	import { startSentry } from '@golan/ui/sentry';
	import { installInputGuards } from '@golan/ui/inputs';
	import Logo from '@golan/ui/Logo.svelte';
	import Icon from '@golan/ui/Icon.svelte';
	import ThemeToggle from '@golan/ui/ThemeToggle.svelte';
	let { data, children } = $props();

	onMount(() => {
		startSentry(data.sentry);
		return installInputGuards();
	});
	// Page changes cross-fade where the browser can (not while the theme is switching).
	onNavigate((nav) => {
		if (!document.startViewTransition || matchMedia('(prefers-reduced-motion: reduce)').matches) return;
		return new Promise((resolve) => document.startViewTransition(async () => { resolve(); await nav.complete; }));
	});
	const here = (h: string) => (h === '/' ? page.url.pathname === '/' : page.url.pathname.startsWith(h));
</script>

<a class="sr-only" href="#isi">Lewati ke konten</a>
<header class="top scroll-shadow">
	<div class="wrap row bar">
		<a class="brand" href="/" aria-label="Golan Event, beranda"><Logo size={34} /></a>
		<nav class="row" aria-label="Utama">
			<a href="/" aria-current={here('/') ? 'page' : undefined}><Icon name="home" size={16} /><span>Jelajah</span></a>
			<a href="/cari" aria-current={here('/cari') ? 'page' : undefined}><Icon name="search" size={16} /><span>Cari</span></a>
			{#if data.me}
				<a href="/tiket" aria-current={here('/tiket') ? 'page' : undefined}><Icon name="ticket" size={16} /><span>Tiket</span></a>
				<a href="/pesanan" aria-current={here('/pesanan') ? 'page' : undefined}><Icon name="wallet" size={16} /><span>Pesanan</span></a>
				<a href="/penyelenggara" aria-current={here('/penyelenggara') ? 'page' : undefined}><Icon name="building" size={16} /><span>Penyelenggara</span></a>
				{#if data.me.roles?.includes('super_admin')}<a href="/admin" aria-current={here('/admin') ? 'page' : undefined}><Icon name="shield" size={16} /><span>Admin</span></a>{/if}
			{/if}
		</nav>
		<div class="row end">
			<ThemeToggle />
			{#if data.me}
				<form method="POST" action="/keluar"><button class="btn ghost sm"><Icon name="log-out" size={16} />Keluar</button></form>
			{:else if page.url.pathname !== '/masuk'}
				<form method="POST" action="/masuk?kembali={encodeURIComponent(page.url.pathname)}"><button class="btn sm"><Icon name="log-in" size={16} />Masuk</button></form>
			{/if}
		</div>
	</div>
</header>

<main id="isi" class="wrap">
	{@render children()}
</main>

<footer class="foot">
	<div class="wrap grid3">
		<div>
			<Logo size={44} />
			<p class="muted">Tiket acara tanpa drama. Antre adil, bayar QRIS, tiket langsung di ponsel.</p>
		</div>
		<nav aria-label="Pintasan">
			<h3>Jelajah</h3>
			<a href="/">Acara terbaru</a>
			<a href="/cari">Cari acara</a>
			<a href="/tiket">Tiket saya</a>
		</nav>
		<nav aria-label="Penyelenggara">
			<h3>Penyelenggara</h3>
			<a href="/penyelenggara">Kelola acara</a>
			<a href="/penyelenggara">Check-in dan keuangan</a>
		</nav>
	</div>
	<p class="wrap muted small">© Golan Event</p>
</footer>

<style>
	.top { background: color-mix(in srgb, var(--color-surface) 88%, transparent); backdrop-filter: blur(14px); border-bottom: 1px solid var(--color-border); position: sticky; top: 0; z-index: 10; }
	.bar { justify-content: space-between; padding-block: var(--space-2); flex-wrap: nowrap; gap: var(--space-4); }
	.brand { color: var(--color-text); text-decoration: none; }
	nav.row { gap: var(--space-1); flex: 1; justify-content: center; }
	nav a { color: var(--color-text); text-decoration: none; font-weight: var(--weight-bold); font-size: var(--text-xs); padding: 0 var(--space-3); border-radius: var(--radius-pill); min-height: 40px; display: inline-flex; align-items: center; gap: 6px; transition: background var(--duration-fast); }
	nav a:hover { background: var(--color-primary-soft); }
	nav a[aria-current='page'] { background: var(--tinta); color: #fff; }
	:global(:root[data-theme='dark']) nav a[aria-current='page'] { background: var(--kuning); color: var(--tinta); }
	.end { flex-wrap: nowrap; gap: var(--space-2); }
	.end form { margin: 0; }
	:global(.btn.sm) { min-height: 44px; font-size: var(--text-xs); padding: 0 var(--space-4); }
	.foot { margin-top: var(--space-16); background: var(--color-surface); border-top: 1px solid var(--color-border); padding-block: var(--space-12) var(--space-6); }
	.grid3 { display: grid; gap: var(--space-8); grid-template-columns: 1.5fr 1fr 1fr; }
	.foot h3 { font-size: var(--text-xs); text-transform: uppercase; letter-spacing: 0.08em; color: var(--color-text-muted); }
	.foot nav a { display: block; color: var(--color-text); text-decoration: none; padding: 4px 0; }
	.foot nav a:hover { text-decoration: underline; }
	.small { font-size: var(--text-xs); margin-top: var(--space-8); }
	@media (max-width: 860px) {
		.bar { flex-wrap: wrap; }
		nav.row { order: 3; flex-basis: 100%; justify-content: flex-start; overflow-x: auto; scrollbar-width: none; padding-bottom: var(--space-1); }
		nav a { white-space: nowrap; }
		.grid3 { grid-template-columns: 1fr; }
	}
</style>
