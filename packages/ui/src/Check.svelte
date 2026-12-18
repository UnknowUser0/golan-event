<script lang="ts">
	import type { Snippet } from 'svelte';
	// A checkbox drawn by the app. Posts `value` under `name` only while checked, like <input type=checkbox>.
	let { name, checked = $bindable(false), value = 'on', id, children, onchange }: {
		name?: string; checked?: boolean; value?: string; id?: string; children?: Snippet; onchange?: (c: boolean) => void;
	} = $props();
</script>

{#if name && checked}<input type="hidden" {name} {value} />{/if}
<button type="button" {id} class="chk" role="checkbox" aria-checked={checked} onclick={() => { checked = !checked; onchange?.(checked); }}>
	<span class="box" class:on={checked} aria-hidden="true">
		<svg viewBox="0 0 24 24" width="16" height="16" fill="none" stroke="currentColor" stroke-width="3.5" stroke-linecap="round" stroke-linejoin="round"><path d="m5 12 5 5L20 7" /></svg>
	</span>
	{#if children}<span class="txt">{@render children()}</span>{/if}
</button>

<style>
	.chk { display: inline-flex; align-items: center; gap: var(--space-3); min-height: 44px; padding: 0; background: none; border: 0; color: var(--color-text); font: inherit; cursor: pointer; text-align: left; }
	.box { flex: none; width: 26px; height: 26px; display: grid; place-items: center; border-radius: 9px; border: 2px solid var(--color-text-muted); background: var(--color-surface); color: transparent; transition: background var(--duration-fast), border-color var(--duration-fast), transform var(--duration-base) var(--ease-out); }
	.box.on { background: var(--color-primary); border-color: var(--color-primary); color: var(--color-on-primary); }
	.chk:hover .box { border-color: var(--color-text); }
	.chk:active .box { transform: scale(0.86); }
	.chk:focus-visible { outline: 3px solid var(--color-focus); outline-offset: 2px; border-radius: 10px; }
	.box svg { stroke-dasharray: 24; stroke-dashoffset: 24; transition: stroke-dashoffset 0.22s var(--ease-out); }
	.box.on svg { stroke-dashoffset: 0; }
</style>
