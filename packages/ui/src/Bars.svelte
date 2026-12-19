<script lang="ts">
	// A column chart for one series over time. Hover or focus a column for its value;
	// the same numbers are in a table for screen readers.
	type Point = { label: string; value: number; hint?: string };
	let { data, format = (n: number) => String(n), height = 180, title }: { data: Point[]; format?: (n: number) => string; height?: number; title: string } = $props();
	const nice = (n: number) => {
		if (n <= 0) return 2;
		const p = 10 ** Math.floor(Math.log10(n));
		// 1, 2, 4, 6, 8, 10: the midpoint stays a whole number (min top 2).
		return Math.max(2, ([1, 2, 4, 6, 8, 10].find((s) => s * p >= n) ?? 10) * p);
	};
	const top = $derived(nice(Math.max(0, ...data.map((d) => d.value))));
	const ticks = $derived([top, top / 2, 0]);
	const every = $derived(Math.ceil(data.length / 7));
	const empty = $derived(data.every((d) => d.value === 0));
	let at = $state(-1);
</script>

<figure class="ch" aria-label={title}>
	<div class="plot" style:height="{height}px">
		<div class="y" aria-hidden="true">{#each ticks as t}<span>{format(t)}</span>{/each}</div>
		<div class="area">
			<div class="grid" aria-hidden="true"><i></i><i></i><i></i></div>
			<div class="cols">
				{#each data as d, i (i)}
					<!-- svelte-ignore a11y_no_noninteractive_tabindex -->
					<div class="col" role="img" tabindex="0" aria-label="{d.label}: {format(d.value)}" onpointerenter={() => (at = i)} onpointerleave={() => (at = -1)} onfocus={() => (at = i)} onblur={() => (at = -1)}>
						<span class="bar" style:height="{(d.value / top) * 100}%" class:zero={d.value === 0}></span>
						{#if at === i}<span class="tip" class:right={i > data.length / 2}><b>{format(d.value)}</b>{d.label}{#if d.hint}<br />{d.hint}{/if}</span>{/if}
					</div>
				{/each}
			</div>
			{#if empty}<p class="none">Belum ada data</p>{/if}
		</div>
	</div>
	<div class="x" aria-hidden="true">{#each data as d, i (i)}<span>{i % every === 0 ? d.label : ''}</span>{/each}</div>
	<div class="sr-only"><table><caption>{title}</caption><tbody>{#each data as d}<tr><th scope="row">{d.label}</th><td>{format(d.value)}</td></tr>{/each}</tbody></table></div>
</figure>

<style>
	.ch { margin: 0; display: grid; gap: var(--space-2); }
	.plot { display: grid; grid-template-columns: auto 1fr; gap: var(--space-2); }
	.y { display: flex; flex-direction: column; justify-content: space-between; align-items: flex-end; font-size: var(--text-xs); color: var(--color-text-muted); font-variant-numeric: tabular-nums; line-height: 1; }
	.area { position: relative; }
	.grid { position: absolute; inset: 0; display: flex; flex-direction: column; justify-content: space-between; }
	.grid i { border-top: 1px solid var(--color-border); }
	.cols { position: relative; height: 100%; display: flex; gap: 2px; align-items: flex-end; }
	.col { position: relative; flex: 1; height: 100%; display: flex; align-items: flex-end; justify-content: center; outline: none; }
	.bar { width: 100%; max-width: 28px; background: var(--color-link); border-radius: 4px 4px 0 0; min-height: 2px; transition: opacity var(--duration-fast); }
	.bar.zero { background: var(--color-border); }
	.cols:hover .bar, .cols:focus-within .bar { opacity: 0.45; }
	.col:hover .bar, .col:focus-visible .bar { opacity: 1; }
	.col:focus-visible { outline: 2px solid var(--color-focus); outline-offset: 2px; border-radius: 4px; }
	.tip { position: absolute; bottom: calc(100% - 4px); left: 50%; translate: -50% 0; z-index: 5; min-width: max-content; padding: 6px 10px; border-radius: 10px; background: var(--color-text); color: var(--color-bg); font-size: var(--text-xs); line-height: 1.35; pointer-events: none; }
	.tip b { display: block; font-size: var(--text-sm); }
	.tip.right { left: auto; right: 0; translate: 0 0; }
	.none { position: absolute; inset: 0; margin: 0; display: grid; place-items: center; color: var(--color-text-muted); font-size: var(--text-sm); }
	.x { display: flex; gap: 2px; padding-left: 0; margin-left: auto; width: calc(100% - 2.6rem); font-size: var(--text-xs); color: var(--color-text-muted); }
	.x span { flex: 1; text-align: center; white-space: nowrap; overflow: visible; }
</style>
