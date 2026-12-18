<script lang="ts">
	import EventCard from '@golan/ui/EventCard.svelte';
	import Icon from '@golan/ui/Icon.svelte';
	import Pager from '@golan/ui/Pager.svelte';
	let { data } = $props();
	const f = $derived(data.f);
	const total = $derived(Number(data.res.total ?? 0));
	const active = $derived([f.kategori, f.kota, f.gratis ? 'Gratis' : ''].filter(Boolean).length);
	// A long city list is cut to the biggest few; the rest sit behind "Lihat semua".
	let allCities = $state(false);
	let showFilters = $state(false);
	const cities = $derived(allCities ? (data.res.cities ?? []) : (data.res.cities ?? []).slice(0, 8));

	/** Same search with some filters changed; page resets unless given. */
	function link(change: Record<string, string>): string {
		const p = new URLSearchParams();
		const next = { q: f.q, kategori: f.kategori, kota: f.kota, gratis: f.gratis ? '1' : '', urut: f.urut, ...change };
		for (const [k, v] of Object.entries(next)) if (v) p.set(k, v);
		return `?${p}`;
	}
</script>

<svelte:head><title>{f.q ? `${f.q} — ` : ''}Cari acara · Golan Event</title></svelte:head>

<div class="page">
	<header class="head">
		<h1>{f.q ? `Hasil untuk “${f.q}”` : 'Cari acara'}</h1>
		<form class="search" method="GET" role="search">
			<Icon name="search" size={20} />
			<label class="sr-only" for="q">Kata kunci</label>
			<input id="q" name="q" type="search" placeholder="Konser, workshop, nama kota…" value={f.q} maxlength="200" />
			{#if f.kategori}<input type="hidden" name="kategori" value={f.kategori} />{/if}
			{#if f.kota}<input type="hidden" name="kota" value={f.kota} />{/if}
			{#if f.gratis}<input type="hidden" name="gratis" value="1" />{/if}
			{#if f.urut}<input type="hidden" name="urut" value={f.urut} />{/if}
			<button class="btn sm">Cari</button>
		</form>
	</header>

	<button type="button" class="btn soft toggle" aria-expanded={showFilters} aria-controls="filters" onclick={() => (showFilters = !showFilters)}><Icon name="filter" size={18} /> Filter{active ? ` (${active})` : ''}</button>
	<div class="layout">
		<aside id="filters" class="filters card" class:open={showFilters} aria-label="Filter">
			<div class="fh">
				<h2>Filter</h2>
				{#if active || f.urut}<a class="reset" href={link({ kategori: '', kota: '', gratis: '', urut: '' })}>Atur ulang</a>{/if}
			</div>
			<a class="opt" class:on={f.gratis} href={link({ gratis: f.gratis ? '' : '1' })} aria-current={f.gratis ? 'true' : undefined}><span class="box" aria-hidden="true">{#if f.gratis}<Icon name="check" size={14} />{/if}</span>Gratis saja</a>
			<div class="fg">
				<h3>Urutkan</h3>
				{#each [['', f.q ? 'Paling cocok' : 'Paling dekat waktunya'], ...(f.q ? [['terdekat', 'Paling dekat waktunya']] : []), ['termurah', 'Termurah']] as [v, l] (v)}
					<a class="opt" class:on={f.urut === v} href={link({ urut: v })} aria-current={f.urut === v ? 'true' : undefined}><span class="dot" aria-hidden="true"></span>{l}</a>
				{/each}
			</div>
			{#if data.res.categories?.length || f.kategori}
				<div class="fg">
					<h3>Kategori</h3>
					{#if f.kategori}<a class="opt on" href={link({ kategori: '' })} aria-label="Hapus filter kategori {f.kategori}"><span class="dot" aria-hidden="true"></span>{f.kategori} <Icon name="x" size={14} /></a>{/if}
					{#each (data.res.categories ?? []).filter((c) => c.value !== f.kategori) as c (c.value)}
						<a class="opt" href={link({ kategori: c.value })}><span class="dot" aria-hidden="true"></span>{c.value}<span class="n">{c.count}</span></a>
					{/each}
				</div>
			{/if}
			{#if data.res.cities?.length || f.kota}
				<div class="fg">
					<h3>Kota</h3>
					{#if f.kota}<a class="opt on" href={link({ kota: '' })} aria-label="Hapus filter kota {f.kota}"><span class="dot" aria-hidden="true"></span>{f.kota} <Icon name="x" size={14} /></a>{/if}
					{#each cities.filter((c) => c.value !== f.kota) as c (c.value)}
						<a class="opt" href={link({ kota: c.value })}><span class="dot" aria-hidden="true"></span>{c.value}<span class="n">{c.count}</span></a>
					{/each}
					{#if !allCities && (data.res.cities?.length ?? 0) > 8}<button type="button" class="more" onclick={() => (allCities = true)}>Lihat semua kota</button>{/if}
				</div>
			{/if}
		</aside>

		<section class="results" aria-label="Hasil pencarian">
			{#if data.failed}
				<div class="card" role="alert"><p>Pencarian sedang bermasalah. Coba lagi sebentar lagi, atau <a href="/">lihat semua acara</a>.</p></div>
			{:else if data.hits.length}
				<p class="muted count" aria-live="polite">{total} acara ditemukan{#if data.res.totalPages > 1} · halaman {f.halaman} dari {data.res.totalPages}{/if}</p>
				<div class="grid">
					{#each data.hits as h (h.id)}
						<EventCard event={h} cover={data.covers[h.coverMediaId]?.card} />
					{/each}
				</div>
				<Pager page={f.halaman} pages={data.res.totalPages} href={(p) => link({ halaman: String(p) })} label="Halaman hasil" />
			{:else}
				<div class="card empty"><Icon name="search" size={32} /><p>Belum ada acara yang cocok. Coba kata lain atau hapus beberapa filter.</p>{#if active || f.q}<a class="btn soft" href="/cari">Hapus semua filter</a>{/if}</div>
			{/if}
		</section>
	</div>
</div>

<style>
	.page { display: grid; gap: var(--space-6); }
	.head { display: grid; gap: var(--space-4); }
	.head h1 { margin: 0; font-size: clamp(1.8rem, 5vw, 2.8rem); overflow-wrap: anywhere; }
	.search { display: flex; align-items: center; gap: var(--space-3); min-height: 60px; padding: 0 var(--space-2) 0 var(--space-5, 20px); border-radius: 999px; border: 2px solid var(--color-text); background: var(--color-surface); box-shadow: 4px 4px 0 var(--color-text); color: var(--color-text-muted); }
	.search:focus-within { border-color: var(--color-focus); }
	.search input[type='search'] { flex: 1; min-width: 0; border: 0; outline: 0; background: transparent; box-shadow: none; padding: 0; min-height: 0; color: var(--color-text); font: inherit; }
	.layout { display: grid; gap: var(--space-6); align-items: start; }
	@media (min-width: 900px) { .layout { grid-template-columns: 260px minmax(0, 1fr); } .filters { position: sticky; top: var(--space-6); } }
	.filters { display: none; gap: var(--space-4); }
	.filters.open { display: grid; }
	.toggle { justify-self: start; }
	@media (min-width: 900px) { .filters { display: grid; } .toggle { display: none; } }
	.fh { display: flex; justify-content: space-between; align-items: baseline; }
	.fh h2, .fg h3 { margin: 0; font-size: var(--text-base); }
	.reset { font-size: var(--text-sm); }
	.fg { display: grid; gap: var(--space-1); }
	.fg h3 { margin-bottom: var(--space-1); }
	.opt { display: flex; align-items: center; gap: var(--space-3); min-height: 40px; padding: 0 var(--space-2); border-radius: 12px; color: var(--color-text); text-decoration: none; font-size: var(--text-sm); }
	.opt:hover { background: var(--color-primary-soft); }
	.opt.on { font-weight: var(--weight-bold); }
	.opt .n { margin-left: auto; color: var(--color-text-muted); font-size: var(--text-xs); }
	.box, .dot { flex: none; display: grid; place-items: center; width: 20px; height: 20px; border: 2px solid var(--color-text-muted); }
	.box { border-radius: 7px; }
	.dot { border-radius: 50%; }
	.opt.on .box { background: var(--color-primary); border-color: var(--color-primary); color: var(--color-on-primary); }
	.opt.on .dot { background: var(--color-primary); border-color: var(--color-primary); box-shadow: inset 0 0 0 3px var(--color-surface); }
	.more { justify-self: start; border: 0; background: none; padding: var(--space-2); color: var(--color-link, var(--color-primary)); font: inherit; font-size: var(--text-sm); font-weight: var(--weight-bold); cursor: pointer; }
	.count { margin: 0 0 var(--space-3); }
	.empty { display: grid; justify-items: center; gap: var(--space-3); padding: var(--space-12); text-align: center; color: var(--color-text-muted); }
</style>
