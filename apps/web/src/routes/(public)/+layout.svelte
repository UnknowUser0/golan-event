<script lang="ts">
	import { afterNavigate } from '$app/navigation';
	import { page } from '$app/state';
	import Logo from '@golan/ui/Logo.svelte';
	import Icon from '@golan/ui/Icon.svelte';
	import ThemeToggle from '@golan/ui/ThemeToggle.svelte';
	import { workspacesFor } from '#lib/workspaces.ts';
	let { data, children } = $props();
	let menu = $state(false);
	afterNavigate(() => (menu = false));
	const here = (h: string) => (h === '/' ? page.url.pathname === '/' : page.url.pathname.startsWith(h));
	const spaces = $derived(workspacesFor(data.me));
</script>

<header class="top">
	<div class="bar">
		<a class="brand" href="/" aria-label="Golan Event, beranda"><Logo size={34} /></a>
		<nav class="row" id="menu" class:open={menu} aria-label="Utama">
			<a href="/cari" aria-current={here('/cari') || here('/acara') ? 'page' : undefined}><Icon name="search" size={16} /><span>Cari acara</span></a>
			{#if data.me}
				<a href={spaces[0]?.home ?? '/mulai'} aria-current={spaces.some((w) => here(w.home)) ? 'page' : undefined}><Icon name="layout" size={16} /><span>Workspace</span></a>
			{/if}
		</nav>
		<div class="row end">
			<ThemeToggle />
			<button type="button" class="burger" aria-expanded={menu} aria-controls="menu" aria-label={menu ? 'Tutup menu' : 'Buka menu'} onclick={() => (menu = !menu)}>
				<Icon name={menu ? 'x' : 'menu'} size={20} />
			</button>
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
			<span class="onink"><Logo size={44} /></span>
			<p>Tiket acara tanpa drama. Antre adil, bayar QRIS, tiket langsung di ponsel.</p>
		</div>
		<nav aria-label="Jelajah">
			<h3>Jelajah</h3>
			<a href="/">Beranda</a>
			<a href="/cari">Cari acara</a>
			<a href="/tiket">Tiket saya</a>
		</nav>
		<nav aria-label="Penyelenggara">
			<h3>Penyelenggara</h3>
			<a href="/penyelenggara">Mulai jual tiket</a>
			<a href="/penyelenggara">Masuk ke dasbor</a>
		</nav>
		<nav aria-label="Golan Event">
			<h3>Golan Event</h3>
			<a href="/tentang">Tentang</a>
			<a href="/bantuan">Bantuan</a>
			<a href="/syarat">Syarat layanan</a>
			<a href="/privasi">Kebijakan privasi</a>
		</nav>
	</div>
	<div class="wrap fine"><span>© Golan Event</span><span>Foto: <a href="https://unsplash.com/photos/Uc7POpvxIj8">Pierre Goiffon</a>, <a href="https://unsplash.com/photos/ubwn8GI9-2o">Marcel Strauss</a>, <a href="https://unsplash.com/photos/9zh8fSUQb8w">Priyanka Chechi</a>, <a href="https://unsplash.com/photos/XM_qzmWSz-Q">Allen Boguslavsky</a>, <a href="https://unsplash.com/photos/66RxrYlPShI">Nathan Dumlao</a> di Unsplash</span></div>
</footer>

<style>
	/* A floating pill: solid (no backdrop blur, which is costly on phones), inked border. */
	.top { position: sticky; top: 12px; z-index: 20; padding-inline: var(--space-3); pointer-events: none; }
	.bar {
		pointer-events: auto; max-width: 1080px; margin-inline: auto; display: flex; align-items: center; justify-content: space-between; gap: var(--space-3);
		padding: 6px 8px 6px var(--space-4); border-radius: var(--radius-pill);
		background: color-mix(in srgb, var(--color-surface) 94%, transparent);
		border: 2px solid var(--color-text); box-shadow: 0 8px 0 -4px rgb(14 19 48 / 0.12);
	}
	.brand { color: var(--color-text); text-decoration: none; }
	nav.row { gap: 2px; flex: 1; justify-content: center; flex-wrap: nowrap; }
	.bar nav a { color: var(--color-text); text-decoration: none; font-weight: var(--weight-bold); font-size: var(--text-xs); padding: 0 var(--space-3); border-radius: var(--radius-pill); min-height: 44px; display: inline-flex; align-items: center; gap: 6px; transition: background var(--duration-fast); white-space: nowrap; }
	.bar nav a:hover { background: var(--color-primary-soft); }
	.bar nav a[aria-current='page'] { background: var(--tinta); color: #fff; }
	:global(:root[data-theme='dark']) .bar nav a[aria-current='page'] { background: var(--kuning); color: var(--tinta); }
	.end { flex-wrap: nowrap; gap: var(--space-2); }
	.end form { margin: 0; }
	/* the sign-in button is the yellow sticker of the bar */
	.end :global(.btn:not(.ghost)) { background: var(--kuning); color: var(--tinta); border: 2px solid var(--tinta); }
	.foot { margin-top: var(--space-16); background: var(--color-footer); color: #fff; padding-block: var(--space-12) var(--space-6); }
	.grid3 { display: grid; gap: var(--space-8); grid-template-columns: 1.4fr 1fr 1fr 1fr; }
	.foot p { opacity: 0.75; max-width: 26ch; margin-top: var(--space-3); }
	.foot h3 { font-size: var(--text-xs); color: #b9bedb; font-family: var(--font-sans); font-weight: var(--weight-bold); letter-spacing: 0; }
	.foot nav a { display: block; color: #fff; text-decoration: none; padding: 8px 0; min-height: 44px; transition: color var(--duration-fast), translate var(--duration-base) var(--ease-out); }
	.foot nav a:hover { color: var(--kuning); translate: 4px 0; }
	.onink { color: #fff; }
	.fine { display: flex; justify-content: space-between; flex-wrap: wrap; gap: var(--space-4); margin-top: var(--space-8); padding-top: var(--space-4); border-top: 1px solid rgb(255 255 255 / 0.22); font-size: var(--text-xs); color: #b9bedb; }
	.burger { display: none; width: 44px; height: 44px; padding: 0; border-radius: 50%; border: 1px solid var(--color-border); background: var(--color-surface); color: var(--color-text); cursor: pointer; place-items: center; }
	.fine a { color: inherit; text-decoration: underline; }
	@media (max-width: 860px) {
		.bar { flex-wrap: wrap; border-radius: 28px; padding: 8px; }
		.burger { display: grid; }
		nav.row { display: none; order: 3; flex-basis: 100%; flex-direction: column; align-items: stretch; gap: 4px; padding: 6px 0 4px; }
		nav.row.open { display: flex; animation: golan-fade-up 0.3s var(--ease-out) both; }
		nav.row a { min-height: 48px; font-size: var(--text-base); }
		.grid3 { grid-template-columns: 1fr 1fr; }
		.grid3 > :first-child { grid-column: 1 / -1; }
	}

	main { padding-top: var(--space-4); flex: 1 0 auto; width: 100%; }
</style>
