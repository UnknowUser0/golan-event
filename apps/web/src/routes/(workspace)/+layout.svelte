<script lang="ts">
	import { afterNavigate } from '$app/navigation';
	import { page } from '$app/state';
	import Logo from '@golan/ui/Logo.svelte';
	import Icon from '@golan/ui/Icon.svelte';
	import ThemeToggle from '@golan/ui/ThemeToggle.svelte';
	import { linksFor, workspaceAt, workspacesFor } from '#lib/workspaces.ts';
	let { data, children } = $props();
	let open = $state(false);
	afterNavigate(() => (open = false));
	const spaces = $derived(workspacesFor(data.me));
	const current = $derived(workspaceAt(page.url.pathname) ?? spaces[0]);
	const on = (h: string) => (h === current.home ? page.url.pathname === h || page.url.pathname.startsWith(h + '/') && !linksFor(current, data.me).some((l) => l.href !== h && page.url.pathname.startsWith(l.href)) : page.url.pathname.startsWith(h));
</script>

<div class="shell">
	<header class="mbar">
		<a href="/" aria-label="Golan Event, situs publik"><Logo size={30} /></a>
		<strong>{current.label}</strong>
		<button type="button" class="burger" aria-expanded={open} aria-controls="ws-side" aria-label={open ? 'Tutup menu' : 'Buka menu'} onclick={() => (open = !open)}><Icon name={open ? 'x' : 'menu'} size={20} /></button>
	</header>
	<aside id="ws-side" class:open>
		<a class="brand" href="/" aria-label="Golan Event, situs publik"><Logo size={34} /></a>
		<nav class="spaces" aria-label="Workspace">
			{#each spaces as w (w.id)}
				<a href={w.home} class:cur={w.id === current.id} aria-current={w.id === current.id ? 'true' : undefined}><Icon name={w.icon} size={18} /><span>{w.label}</span></a>
			{/each}
		</nav>
		<nav class="links" aria-label="Menu {current.label}">
			{#each linksFor(current, data.me) as l (l.href)}
				<a href={l.href} aria-current={on(l.href) ? 'page' : undefined}><Icon name={l.icon} size={16} /><span>{l.label}</span></a>
			{/each}
		</nav>
		<div class="foot">
			<p class="who">{data.me?.name ?? data.me?.email ?? ''}</p>
			<div class="row"><ThemeToggle /><a class="btn ghost sm" href="/"><Icon name="home" size={16} />Situs publik</a></div>
			<form method="POST" action="/keluar"><button class="btn ghost sm"><Icon name="log-out" size={16} />Keluar</button></form>
		</div>
	</aside>
	<main id="isi">{@render children()}</main>
</div>

<style>
	.shell { display: grid; grid-template-columns: 260px minmax(0, 1fr); flex: 1 0 auto; min-height: 100dvh; }
	aside { position: sticky; top: 0; height: 100dvh; display: flex; flex-direction: column; gap: var(--space-6); padding: var(--space-6) var(--space-4); background: var(--color-surface); border-right: 2px solid var(--color-text); overflow-y: auto; }
	.brand { color: var(--color-text); text-decoration: none; }
	nav { display: grid; gap: 4px; }
	nav a { display: flex; align-items: center; gap: var(--space-2); min-height: 44px; padding: 0 var(--space-3); border-radius: 14px; color: var(--color-text); text-decoration: none; font-weight: var(--weight-bold); font-size: var(--text-sm); transition: background var(--duration-fast), translate var(--duration-base) var(--ease-out); }
	nav a:hover { background: var(--color-primary-soft); translate: 3px 0; }
	.spaces { padding-bottom: var(--space-4); border-bottom: 1.5px dashed var(--color-border); }
	.spaces a.cur { background: var(--kuning); color: var(--tinta); }
	.links a[aria-current='page'] { background: var(--tinta); color: #fff; }
	:global(:root[data-theme='dark']) .links a[aria-current='page'] { background: var(--kuning); color: var(--tinta); }
	.foot { margin-top: auto; display: grid; gap: var(--space-3); }
	.foot form { margin: 0; }
	.foot .btn { width: 100%; justify-content: center; }
	.foot .row { flex-wrap: nowrap; gap: var(--space-2); }
	.who { font-size: var(--text-xs); color: var(--color-text-muted); overflow: hidden; text-overflow: ellipsis; white-space: nowrap; margin: 0; }
	main { padding: var(--space-6) var(--space-6) var(--space-16); max-width: 1100px; width: 100%; }
	.mbar { display: none; }
	@media (max-width: 860px) {
		.shell { grid-template-columns: 1fr; }
		.mbar { display: flex; align-items: center; justify-content: space-between; gap: var(--space-3); position: sticky; top: 0; z-index: 30; padding: 8px var(--space-4); background: var(--color-surface); border-bottom: 2px solid var(--color-text); }
		.burger { width: 44px; height: 44px; display: grid; place-items: center; border-radius: 50%; border: 1px solid var(--color-border); background: var(--color-surface); color: var(--color-text); cursor: pointer; }
		aside { display: none; position: fixed; inset: 60px 0 0 0; z-index: 29; height: auto; border-right: 0; animation: golan-fade-up 0.25s var(--ease-out) both; }
		aside.open { display: flex; }
		main { padding: var(--space-4) var(--space-4) var(--space-12); }
	}
</style>
