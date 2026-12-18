<script lang="ts">
	import '../app.css';
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { listen, logto } from '#lib/auth.ts';
	import { register } from '#lib/push.ts';
	import { startSentry } from '@golan/ui/sentry';
	let { children } = $props();

	const tabs = [
		{ href: '/', label: 'Jelajah', icon: 'M12 3 3 10v11h6v-6h6v6h6V10z' },
		{ href: '/cari', label: 'Cari', icon: 'M10 4a6 6 0 1 0 3.9 10.6L19 20l1-1-5.4-5.1A6 6 0 0 0 10 4z' },
		{ href: '/tiket', label: 'Tiket', icon: 'M3 7h18v3a2 2 0 0 0 0 4v3H3v-3a2 2 0 0 0 0-4z' },
		{ href: '/profil', label: 'Profil', icon: 'M12 12a4 4 0 1 0 0-8 4 4 0 0 0 0 8zm-8 8c0-4 4-6 8-6s8 2 8 6z' }
	];
	const current = (href: string) => (href === '/' ? page.url.pathname === '/' : page.url.pathname.startsWith(href));
	// The gate's scanner is full screen: no tabs to tap by accident.
	const bare = $derived(page.url.pathname.startsWith('/panitia/pindai'));

	onMount(() => {
		const dsn = import.meta.env.VITE_SENTRY_DSN;
		startSentry(dsn ? { dsn, environment: import.meta.env.MODE } : null);
		listen(() => {
			register();
			goto('/profil', { invalidateAll: true });
		});
		logto.isAuthenticated().then((yes) => {
			if (yes) register();
		});
	});
</script>

<div class="app" class:bare>
	<main id="isi">{@render children()}</main>
	{#if !bare}
		<nav class="tabs" aria-label="Utama">
			{#each tabs as t (t.href)}
				<a href={t.href} aria-current={current(t.href) ? 'page' : undefined}>
					<svg viewBox="0 0 24 24" aria-hidden="true"><path d={t.icon} /></svg>
					<span>{t.label}</span>
				</a>
			{/each}
		</nav>
	{/if}
</div>

<style>
	.app { min-height: 100dvh; padding-bottom: calc(64px + env(safe-area-inset-bottom)); background: var(--color-bg); }
	.app.bare { padding-bottom: 0; }
	main { padding: calc(var(--space-4) + env(safe-area-inset-top)) var(--space-4) var(--space-4); }
	.bare main { padding: 0; }
	.tabs {
		position: fixed; inset: auto 0 0 0; display: grid; grid-template-columns: repeat(4, 1fr);
		background: var(--color-surface); border-top: 1px solid var(--color-border);
		padding-bottom: env(safe-area-inset-bottom);
	}
	.tabs a {
		display: flex; flex-direction: column; align-items: center; justify-content: center; gap: 2px;
		min-height: 64px; color: var(--color-text-muted); transition: color var(--duration-fast); text-decoration: none; font-size: var(--text-xs); font-weight: var(--weight-medium);
	}
	.tabs a[aria-current='page'] { color: var(--color-text); font-weight: var(--weight-extrabold); }
	.tabs a[aria-current='page'] svg { background: var(--kuning); color: var(--tinta); padding: 4px 14px; width: 56px; height: 32px; border-radius: var(--radius-pill); box-sizing: border-box; }
	.tabs a[aria-current='page'] svg { fill: var(--tinta); }
	.tabs svg { width: 24px; height: 24px; fill: currentColor; }
</style>
