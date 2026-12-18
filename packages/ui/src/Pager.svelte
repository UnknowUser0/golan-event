<script lang="ts">
	import Icon from './Icon.svelte';
	// Three ways to page, one look:
	//  - numbered links:   page + pages + href(p)      (server pages by number, e.g. search)
	//  - numbered buttons: page + pages + onpage(p)    (list already loaded, sliced in the browser)
	//  - cursor:           next + nextHref(token)      (server only knows "the page after this one")
	let { page = 1, pages = 1, href, onpage, next = '', nextHref, firstHref, total, label = 'Halaman' }: {
		page?: number; pages?: number; href?: (p: number) => string; onpage?: (p: number) => void;
		next?: string; nextHref?: (t: string) => string; firstHref?: string; total?: number; label?: string;
	} = $props();

	// 1 … 4 5 [6] 7 8 … 20: always the ends and two neighbours, never more than 7 slots.
	const slots = $derived.by(() => {
		const out: (number | '…')[] = [];
		for (let p = 1; p <= pages; p++) {
			if (p === 1 || p === pages || Math.abs(p - page) <= 1 || (page <= 3 && p <= 4) || (page >= pages - 2 && p >= pages - 3)) out.push(p);
			else if (out[out.length - 1] !== '…') out.push('…');
		}
		return out;
	});
	const go = (e: MouseEvent, p: number) => { if (onpage) { e.preventDefault(); onpage(p); } };
</script>

{#if pages > 1}
	<nav class="pager" aria-label={label}>
		{#if total !== undefined}<span class="count">{total} data</span>{/if}
		<a class="step" class:off={page <= 1} aria-disabled={page <= 1} aria-label="Halaman sebelumnya" href={href?.(page - 1) ?? '#'} onclick={(e) => page > 1 && go(e, page - 1)} tabindex={page <= 1 ? -1 : undefined}><Icon name="prev" size={18} /></a>
		{#each slots as s, i (i)}
			{#if s === '…'}<span class="gap" aria-hidden="true">…</span>
			{:else}<a class="num" class:cur={s === page} aria-current={s === page ? 'page' : undefined} href={href?.(s) ?? '#'} onclick={(e) => go(e, s)}>{s}</a>{/if}
		{/each}
		<a class="step" class:off={page >= pages} aria-disabled={page >= pages} aria-label="Halaman berikutnya" href={href?.(page + 1) ?? '#'} onclick={(e) => page < pages && go(e, page + 1)} tabindex={page >= pages ? -1 : undefined}><Icon name="next" size={18} /></a>
	</nav>
{:else if nextHref && (next || firstHref)}
	<nav class="pager" aria-label={label}>
		{#if firstHref}<a class="btn ghost sm" href={firstHref}><Icon name="prev" size={16} /> Kembali ke awal</a>{/if}
		{#if next}<a class="btn soft sm" href={nextHref(next)}>Muat lebih banyak <Icon name="next" size={16} /></a>{/if}
	</nav>
{/if}

<style>
	.pager { display: flex; flex-wrap: wrap; align-items: center; justify-content: center; gap: var(--space-2); margin-top: var(--space-4); }
	.count { margin-right: auto; color: var(--color-text-muted); font-size: var(--text-sm); }
	.num, .step { display: grid; place-items: center; min-width: 40px; height: 40px; padding: 0 var(--space-2); border-radius: 12px; border: 1.5px solid var(--color-border); background: var(--color-surface); color: var(--color-text); font-weight: var(--weight-bold); font-size: var(--text-sm); text-decoration: none; transition: transform var(--duration-fast), background var(--duration-fast); }
	.num:hover, .step:hover { background: var(--color-primary-soft); transform: translateY(-1px); }
	.num.cur { background: var(--color-text); border-color: var(--color-text); color: var(--color-bg); }
	.step.off { opacity: 0.4; pointer-events: none; }
	.gap { min-width: 24px; text-align: center; color: var(--color-text-muted); }
	@media (prefers-reduced-motion: reduce) { .num, .step { transition: none; } .num:hover, .step:hover { transform: none; } }
</style>
