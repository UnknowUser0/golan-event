<script lang="ts">
	import '../app.css';
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import { startSentry } from '@golan/ui/sentry';
	import Logo from '@golan/ui/Logo.svelte';
	let { data, children } = $props();

	onMount(() => {
		startSentry(data.sentry);
	});
</script>

<a class="sr-only" href="#isi">Lewati ke konten</a>
<header class="top">
	<div class="wrap row bar">
		<a class="brand" href="/" aria-label="Golan Event, beranda"><Logo size={34} /></a>
		<nav class="row" aria-label="Utama">
			<a href="/">Jelajah</a>
			<a href="/cari">Cari</a>
			{#if data.me}
				<a href="/tiket">Tiket</a>
				<a href="/pesanan">Pesanan</a>
				<a href="/penyelenggara">Penyelenggara</a>
				{#if data.me.roles?.includes('super_admin')}<a href="/admin">Admin</a>{/if}
				<form method="POST" action="/keluar"><button class="btn ghost sm">Keluar</button></form>
			{:else if page.url.pathname !== '/masuk'}
				<form method="POST" action="/masuk?kembali={encodeURIComponent(page.url.pathname)}"><button class="btn sm">Masuk dengan Google</button></form>
			{/if}
		</nav>
	</div>
</header>

<main id="isi" class="wrap">
	{@render children()}
</main>

<footer class="wrap foot">
	<Logo size={28} />
	<span class="muted">© Golan Event · Tiket acara tanpa drama</span>
</footer>

<style>
	.top { background: var(--color-surface); border-bottom: 1px solid var(--color-border); position: sticky; top: 0; z-index: 10; }
	.bar { justify-content: space-between; padding-block: var(--space-2); flex-wrap: nowrap; }
	.brand { color: var(--color-text); text-decoration: none; }
	nav { gap: var(--space-1); justify-content: flex-end; }
	nav a { color: var(--color-text); text-decoration: none; font-weight: var(--weight-bold); font-size: var(--text-xs); padding: 10px var(--space-3); border-radius: var(--radius-pill); min-height: 40px; display: inline-flex; align-items: center; }
	nav a:hover { background: var(--color-primary-soft); }
	nav form { margin: 0; }
	:global(.btn.sm) { min-height: 40px; font-size: var(--text-xs); padding: 0 var(--space-4); }
	.foot { display: flex; align-items: center; gap: var(--space-4); font-size: var(--text-xs); padding-block: var(--space-8); flex-wrap: wrap; }
	@media (max-width: 720px) {
		nav { overflow-x: auto; scrollbar-width: none; }
		nav a { white-space: nowrap; }
	}
</style>
