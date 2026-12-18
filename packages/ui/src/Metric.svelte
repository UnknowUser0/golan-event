<script lang="ts">
	import Icon from './Icon.svelte';
	// One headline number. A link when it leads somewhere.
	let { label, value, hint = '', icon = 'chart', href }: { label: string; value: string | number; hint?: string; icon?: string; href?: string } = $props();
</script>

<svelte:element this={href ? 'a' : 'div'} class="card m" {href}>
	<span class="ic"><Icon name={icon} size={18} /></span>
	<span class="l">{label}</span>
	<strong class="display n">{value}</strong>
	{#if hint}<span class="h">{hint}</span>{/if}
</svelte:element>

<style>
	.m { container-type: inline-size; display: grid; gap: 2px; align-content: start; color: inherit; text-decoration: none; transition: translate var(--duration-base) var(--ease-out); }
	a.m:hover { translate: 0 -3px; }
	.ic { width: 34px; height: 34px; display: grid; place-items: center; border-radius: 10px; background: var(--kuning); color: var(--tinta); margin-bottom: var(--space-2); }
	.l { font-size: var(--text-sm); color: var(--color-text-muted); font-weight: var(--weight-bold); }
	.n { font-size: clamp(1.3rem, 12cqi, 2rem); line-height: 1.1; font-variant-numeric: tabular-nums; white-space: nowrap; }
	.h { font-size: var(--text-xs); color: var(--color-text-muted); }
</style>
