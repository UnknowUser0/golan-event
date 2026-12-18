<script lang="ts">
	import type { Snippet } from 'svelte';
	import Icon from '@golan/ui/Icon.svelte';
	import Words from '@golan/ui/Words.svelte';
	let { title, lead, icon, children }: { title: string; lead: string; icon: string; children: Snippet } = $props();
</script>

<svelte:head><title>{title} — Golan Event</title><meta name="description" content={lead} /></svelte:head>

<header class="docs-head">
	<span class="di enter" aria-hidden="true"><Icon name={icon} size={28} /></span>
	<h1><Words text={title} /></h1>
	<p class="muted lead enter" style="--d:300ms">{lead}</p>
</header>
<div class="docs-body">{@render children()}</div>

<style>
	.docs-head { max-width: 46rem; margin: var(--space-12) auto var(--space-8); text-align: center; }
	.di { display: inline-grid; place-items: center; width: 64px; height: 64px; border-radius: 50%; background: var(--kuning); color: var(--tinta); margin-bottom: var(--space-4); }
	h1 { font-size: clamp(2rem, 6vw, 3.5rem); }
	.lead { font-size: var(--text-lg); }
	.docs-body { max-width: 46rem; margin-inline: auto; }
	.docs-body :global(h2) { margin-top: var(--space-8); }
	.docs-body :global(p), .docs-body :global(li) { color: var(--color-text-strong); }
</style>
