<script lang="ts">
	import '../app.css';
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import { startSentry } from '@golan/ui/sentry';
	let { data, children } = $props();

	onMount(() => {
		startSentry(data.sentry);
	});
</script>

<a class="sr-only" href="#isi">Lewati ke konten</a>
<header class="top">
	<div class="wrap row bar">
		<a class="brand" href="/">Golan</a>
		<nav class="row" aria-label="Utama">
			<a href="/">Jelajah</a>
			<a href="/cari">Cari</a>
			{#if data.me}
				<a href="/tiket">Tiket</a>
				<a href="/pesanan">Pesanan</a>
				<a href="/penyelenggara">Penyelenggara</a>
				{#if data.me.roles?.includes('super_admin')}<a href="/admin">Admin</a>{/if}
				<form method="POST" action="/keluar"><button class="btn ghost">Keluar</button></form>
			{:else if page.url.pathname !== '/masuk'}
				<form method="POST" action="/masuk?kembali={encodeURIComponent(page.url.pathname)}"><button class="btn">Masuk dengan Google</button></form>
			{/if}
		</nav>
	</div>
</header>

<main id="isi" class="wrap">
	{@render children()}
</main>

<footer class="wrap muted foot">© Golan Event</footer>

<style>
	.top { background: var(--color-surface); border-bottom: 1px solid var(--color-border); }
	.bar { justify-content: space-between; padding-block: var(--space-2); }
	.brand { font-weight: var(--weight-extrabold); font-size: var(--text-lg); color: var(--color-primary); text-decoration: none; }
	nav a { color: var(--color-text); text-decoration: none; font-weight: var(--weight-medium); }
	nav form { margin: 0; }
	.foot { font-size: var(--text-xs); padding-block: var(--space-8); }
</style>
