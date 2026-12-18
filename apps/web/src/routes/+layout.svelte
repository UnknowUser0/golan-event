<script lang="ts">
	import '../app.css';
	import { onMount } from 'svelte';
	import { onNavigate } from '$app/navigation';
	import { startSentry } from '@golan/ui/sentry';
	import { installInputGuards } from '@golan/ui/inputs';
	import Icon from '@golan/ui/Icon.svelte';
	import Backdrop from '@golan/ui/Backdrop.svelte';
	import Toaster from '@golan/ui/Toaster.svelte';
	import { toast } from '@golan/ui/toast';
	import { page } from '$app/state';
	let { data, children } = $props();

	onMount(() => {
		startSentry(data.sentry);
		return installInputGuards();
	});
	// Every form action answers with { ok } (true or a sentence), { warn } or { error };
	// they all surface as toasts, so pages need no message markup of their own.
	$effect(() => {
		const f = page.form as { ok?: string | boolean; warn?: string; error?: string; saveError?: string } | null;
		if (!f) return;
		if (f.error || f.saveError) toast.error(String(f.error ?? f.saveError));
		else if (f.warn) toast.warn(f.warn);
		else if (f.ok) toast.ok(typeof f.ok === 'string' ? f.ok : 'Tersimpan.');
	});
	// Page changes cross-fade where the browser can (not while the theme is switching).
	onNavigate((nav) => {
		if (!document.startViewTransition || matchMedia('(prefers-reduced-motion: reduce)').matches) return;
		// filters and paging keep the same page, so they do not animate
		if (nav.from?.url.pathname === nav.to?.url.pathname) return;
		return new Promise((resolve) => document.startViewTransition(async () => { resolve(); await nav.complete; }));
	});
</script>

<Backdrop />
<a class="sr-only" href="#isi">Lewati ke konten</a>
{#if data.mock}
	<a class="devchip" href="/dev"><Icon name="settings" size={14} />Mode dev</a>
{/if}
{@render children()}
<Toaster />

<style>
	.devchip { position: fixed; z-index: 60; right: 12px; bottom: 12px; display: inline-flex; gap: 6px; align-items: center; min-height: 44px; padding: 0 14px; border-radius: 999px; background: #0e1330; color: #fff; font-weight: 700; font-size: 0.85rem; text-decoration: none; border: 2px solid #f5b700; }
	:global(.btn.sm) { min-height: 44px; font-size: var(--text-xs); padding: 0 var(--space-4); }
	/* short pages: the footer (or the workspace shell) still fills the window */
	:global(body) { min-height: 100dvh; display: flex; flex-direction: column; }
</style>
