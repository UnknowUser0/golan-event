<script lang="ts">
	// The "Ledakan Perayaan" mark, traced from the final logo (page 3 of the PDF).
	// ponytail: redrawn from a raster trace, not the vector master; swap in the SVG master when available.
	// The ink bar follows the text colour, so the mark reads on light, dark and photo backgrounds.
	let { size = 32, word = true, mono = false }: { size?: number; word?: boolean; mono?: boolean } = $props();
	const bars: [number, number, number, number, string][] = [
		[305, 95, 385, 285, '#ff2e7e'], [455, 145, 455, 270, '#f5b700'], [582, 583, 672, 672, '#ff5a1f'],
		[622, 525, 817, 605, '#1538d6'], [555, 455, 810, 455, 'ink'], [525, 622, 605, 815, '#ff2e7e'],
		[455, 632, 455, 765, '#f5b700'], [305, 815, 385, 622, '#1538d6'], [237, 672, 327, 583, '#ff5a1f'],
		[93, 605, 287, 525, '#ff2e7e'], [145, 455, 275, 455, '#f5b700'], [93, 305, 287, 385, '#1538d6'],
		[237, 235, 327, 325, '#ff5a1f']
	];
</script>

<span class="logo">
	<svg width={size} height={size} viewBox="40 40 840 840" aria-hidden="true">
		{#each bars as [x1, y1, x2, y2, c]}
			<line {x1} {y1} {x2} {y2} stroke={mono || c === 'ink' ? 'currentColor' : c} stroke-width="66" stroke-linecap="round" />
		{/each}
		<circle cx="455" cy="455" r="50" fill={mono ? 'currentColor' : '#ff2e7e'} />
	</svg>
	{#if word}<span class="wm">Golan{#if size >= 40}<br /><em>Event</em>{/if}</span>{:else}<span class="sr-only">Golan Event</span>{/if}
</span>

<style>
	.logo { display: inline-flex; align-items: center; gap: 0.5em; }
	svg { flex: none; }
	.wm { font-family: var(--font-display); font-weight: 800; font-size: 1.25rem; line-height: 0.9; letter-spacing: -0.01em; }
	.wm em { font-style: normal; color: var(--oranye); }
</style>
