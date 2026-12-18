<script lang="ts">
	import '../app.css';
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { listen, logto } from '#lib/auth.ts';
	import { register } from '#lib/push.ts';
	import { startSentry } from '@golan/ui/sentry';
	import { installInputGuards } from '@golan/ui/inputs';
	import Icon from '@golan/ui/Icon.svelte';
	let { children } = $props();

	const tabs = [
		{ href: '/', label: 'Jelajah', icon: 'home' },
		{ href: '/cari', label: 'Cari', icon: 'search' },
		{ href: '/tiket', label: 'Tiket', icon: 'ticket' },
		{ href: '/profil', label: 'Profil', icon: 'user' }
	];
	const current = (href: string) => (href === '/' ? page.url.pathname === '/' : page.url.pathname.startsWith(href));
	// The gate's scanner is full screen: no tabs to tap by accident.
	const bare = $derived(page.url.pathname.startsWith('/panitia/pindai'));

	onMount(() => {
		const dsn = import.meta.env.VITE_SENTRY_DSN;
		startSentry(dsn ? { dsn, environment: import.meta.env.MODE } : null);
		installInputGuards();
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
					<span class="ti"><Icon name={t.icon} size={22} /></span>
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
	.tabs a[aria-current='page'] .ti { background: var(--kuning); color: var(--tinta); }
	.ti { width: 56px; height: 32px; border-radius: 999px; display: grid; place-items: center; transition: background var(--duration-base) var(--ease-out), transform var(--duration-base) var(--ease-out); }
	.tabs a:active .ti { transform: scale(0.9); }
</style>
