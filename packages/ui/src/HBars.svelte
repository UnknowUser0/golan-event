<script lang="ts">
	// A ranked list: one bar per row, value printed at the end of the bar.
	type Row = { label: string; value: number; href?: string };
	let { data, format = (n: number) => String(n), title }: { data: Row[]; format?: (n: number) => string; title: string } = $props();
	const max = $derived(Math.max(1, ...data.map((d) => d.value)));
</script>

<ul class="hb" aria-label={title}>
	{#each data as d, i (i)}
		<li>
			{#if d.href}<a class="lb" href={d.href}>{d.label}</a>{:else}<span class="lb">{d.label}</span>{/if}
			<span class="v">{format(d.value)}</span>
			<span class="tr"><span class="fill" style:width="{Math.max(1.5, (d.value / max) * 100)}%"></span></span>
		</li>
	{:else}
		<li class="none">Belum ada data</li>
	{/each}
</ul>

<style>
	.hb { list-style: none; margin: 0; padding: 0; display: grid; gap: var(--space-3); align-content: space-evenly; height: 100%; }
	li { display: grid; grid-template-columns: 1fr auto; gap: 4px var(--space-3); align-items: baseline; font-size: var(--text-sm); }
	.lb { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; color: inherit; font-weight: var(--weight-bold); text-decoration: none; }
	a.lb:hover { text-decoration: underline; }
	.tr { grid-column: 1 / -1; height: 10px; }
	.fill { display: block; height: 100%; background: var(--color-link); border-radius: 0 4px 4px 0; }
	.v { font-variant-numeric: tabular-nums; text-align: right; }
	.none { display: block; color: var(--color-text-muted); }
</style>
