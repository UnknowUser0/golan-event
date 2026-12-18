<script lang="ts">
	import { TOPICS } from '#lib/topics.ts';
	// Pick up to `max` topics. Selected ones are posted as repeated hidden inputs.
	let { name = 'topics', value = [], max = 3 }: { name?: string; value?: string[]; max?: number } = $props();
	// svelte-ignore state_referenced_locally
	let picked = $state<string[]>([...value]);
	const full = $derived(picked.length >= max);
	const toggle = (v: string) => (picked = picked.includes(v) ? picked.filter((x) => x !== v) : full ? picked : [...picked, v]);
</script>

<div class="topics" role="group" aria-label="Topik, pilih sampai {max}">
	{#each TOPICS as t (t.value)}
		{@const on = picked.includes(t.value)}
		<button type="button" class="chip" class:on aria-pressed={on} disabled={!on && full} onclick={() => toggle(t.value)}>{t.label}</button>
	{/each}
	{#each picked as v (v)}<input type="hidden" {name} value={v} />{/each}
</div>
<p class="hint" aria-live="polite">{picked.length} dari {max} dipilih.</p>

<style>
	.topics { display: flex; flex-wrap: wrap; gap: var(--space-2); }
	.chip { min-height: 44px; padding: 0 var(--space-4); border-radius: 999px; border: 1.5px solid var(--color-border); background: var(--color-surface); color: var(--color-text); font: inherit; font-weight: var(--weight-bold); font-size: var(--text-sm); cursor: pointer; transition: background var(--duration-fast), border-color var(--duration-fast), translate var(--duration-fast); }
	.chip:hover:not(:disabled) { border-color: var(--color-text); translate: 0 -1px; }
	.chip.on { background: var(--kuning); color: var(--tinta); border-color: var(--color-text); }
	.chip:disabled { opacity: 0.45; cursor: not-allowed; }
	.chip:focus-visible { outline: 3px solid var(--color-focus); outline-offset: 2px; }
	@media (prefers-reduced-motion: reduce) { .chip { transition: none; } .chip:hover:not(:disabled) { translate: none; } }
</style>
