<script lang="ts">
	import type { Snippet } from 'svelte';
	import Icon from './Icon.svelte';
	// Show/hide a block with a button (not the browser's <details>). The body animates open and
	// stays in the page for search and no-JS readers.
	let { title, open = $bindable(false), children, class: cls = '' }: { title: string | Snippet; open?: boolean; children: Snippet; class?: string } = $props();
	const uid = `ds-${Math.random().toString(36).slice(2, 8)}`;
</script>

<div class="ds {cls}" class:open>
	<button type="button" class="hd" aria-expanded={open} aria-controls={uid} onclick={() => (open = !open)}>
		<span class="t">{#if typeof title === 'string'}{title}{:else}{@render title()}{/if}</span><Icon name="plus" size={20} />
	</button>
	<div id={uid} class="bd" role="region"><div class="in">{@render children()}</div></div>
</div>

<style>
	.hd { display: flex; align-items: center; justify-content: space-between; gap: var(--space-4); width: 100%; min-height: 44px; padding: 0; background: none; border: 0; color: inherit; font: inherit; font-weight: var(--weight-extrabold); text-align: left; cursor: pointer; }
	.hd :global(svg) { flex: none; transition: rotate var(--duration-base) var(--ease-out); }
	.open .hd :global(svg) { rotate: 45deg; }
	.hd:focus-visible { outline: 3px solid var(--color-focus); outline-offset: 2px; border-radius: 6px; }
	.bd { display: grid; grid-template-rows: 0fr; transition: grid-template-rows 0.45s var(--ease-out); }
	.in { transition: opacity 0.35s ease; }
	.ds:not(.open) .in { opacity: 0; }
	.open .bd { grid-template-rows: 1fr; }
	.in { overflow: hidden; }
	.ds:not(.open) .in { visibility: hidden; }
</style>
