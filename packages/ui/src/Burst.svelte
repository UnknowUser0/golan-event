<script lang="ts">
	import type { Snippet } from 'svelte';
	// A ring of 12 round bars from the logo. `lit` of `total` are coloured; the
	// rest are pale. The waiting room lights them as the queue moves, and the
	// ticket drains them over the 30 s the QR stays valid. The centre is a slot.
	let {
		lit,
		total = 12,
		size = 280,
		label,
		children
	}: { lit: number; total?: number; size?: number; label: string; children?: Snippet } = $props();
	const colours = ['#ff2e7e', '#f5b700', '#ff5a1f', '#1538d6'];
	const bars = $derived(
		Array.from({ length: total }, (_, i) => {
			const a = ((i * 360) / total - 90) * (Math.PI / 180);
			return { x1: 78 * Math.cos(a), y1: 78 * Math.sin(a), x2: 104 * Math.cos(a), y2: 104 * Math.sin(a), on: i < Math.round(lit), c: colours[i % 4] };
		})
	);
</script>

<div class="burst" style="width:{size}px;height:{size}px" role="img" aria-label={label}>
	<svg viewBox="-112 -112 224 224" aria-hidden="true">
		{#each bars as b}
			<line x1={b.x1} y1={b.y1} x2={b.x2} y2={b.y2} stroke={b.on ? b.c : 'var(--color-unlit)'} stroke-width="13" stroke-linecap="round" />
		{/each}
	</svg>
	<div class="in">{@render children?.()}</div>
</div>

<style>
	.burst { container-type: inline-size; position: relative; margin-inline: auto; max-width: 100%; }
	svg { position: absolute; inset: 0; width: 100%; height: 100%; }
	line { transition: stroke var(--duration-base) var(--ease-out); }
	.in { position: absolute; inset: 22%; display: grid; place-content: center; text-align: center; }
</style>
