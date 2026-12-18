<script lang="ts">
	import EventCard from '@golan/ui/EventCard.svelte';
	import Icon from '@golan/ui/Icon.svelte';
	let { data } = $props();
	const f = $derived(data.f);

	/** Same search with some filters changed; page resets unless given. */
	function link(change: Record<string, string>): string {
		const p = new URLSearchParams();
		const next = { q: f.q, kategori: f.kategori, kota: f.kota, gratis: f.gratis ? '1' : '', urut: f.urut, ...change };
		for (const [k, v] of Object.entries(next)) if (v) p.set(k, v);
		return `?${p}`;
	}
</script>

<svelte:head><title>{f.q ? `${f.q} — ` : ''}Cari acara · Golan Event</title></svelte:head>

<h1>Cari acara</h1>
<form class="search" method="GET" role="search">
	<label class="sr-only" for="q">Kata kunci</label>
	<input id="q" name="q" type="search" placeholder="Konser, workshop, nama kota…" value={f.q} maxlength="200" />
	{#if f.kategori}<input type="hidden" name="kategori" value={f.kategori} />{/if}
	{#if f.kota}<input type="hidden" name="kota" value={f.kota} />{/if}
	<label class="check"><input type="checkbox" name="gratis" value="1" checked={f.gratis} /> Gratis saja</label>
	<label class="sr-only" for="urut">Urutkan</label>
	<select id="urut" name="urut" value={f.urut}>
		<option value="">{f.q ? 'Paling cocok' : 'Paling dekat waktunya'}</option>
		<option value="terdekat">Paling dekat waktunya</option>
		<option value="termurah">Termurah</option>
	</select>
	<button class="btn">Cari</button>
</form>

{#if data.res.categories?.length || data.res.cities?.length || f.kategori || f.kota}
	<div class="facets">
		{#if f.kategori}<a class="chip on" href={link({ kategori: '' })} aria-label="Hapus filter kategori">{f.kategori} <Icon name="x" size={14} /></a>{/if}
		{#if f.kota}<a class="chip on" href={link({ kota: '' })} aria-label="Hapus filter kota">{f.kota} <Icon name="x" size={14} /></a>{/if}
		{#if !f.kategori}
			{#each data.res.categories ?? [] as c (c.value)}
				<a class="chip" href={link({ kategori: c.value })}>{c.value} <span class="muted">{c.count}</span></a>
			{/each}
		{/if}
		{#if !f.kota}
			{#each data.res.cities ?? [] as c (c.value)}
				<a class="chip" href={link({ kota: c.value })}>{c.value} <span class="muted">{c.count}</span></a>
			{/each}
		{/if}
	</div>
{/if}

{#if data.failed}
	<div class="card" role="alert"><p>Pencarian sedang bermasalah. Coba lagi sebentar lagi, atau <a href="/">lihat semua acara</a>.</p></div>
{:else if data.hits.length}
	<p class="muted" aria-live="polite">{data.res.total} acara ditemukan</p>
	<div class="grid">
		{#each data.hits as h (h.id)}
			<EventCard event={h} cover={data.covers[h.coverMediaId]?.card} />
		{/each}
	</div>
	{#if data.res.totalPages > 1}
		<nav class="row pages" aria-label="Halaman hasil">
			{#if f.halaman > 1}<a class="btn soft" href={link({ halaman: String(f.halaman - 1) })}>Sebelumnya</a>{/if}
			<span class="muted">Halaman {f.halaman} dari {data.res.totalPages}</span>
			{#if f.halaman < data.res.totalPages}<a class="btn soft" href={link({ halaman: String(f.halaman + 1) })}>Berikutnya</a>{/if}
		</nav>
	{/if}
{:else}
	<div class="card"><p>Belum ada acara yang cocok. Coba kata lain atau hapus beberapa filter.</p></div>
{/if}

<style>
	.search { display: flex; flex-wrap: wrap; gap: var(--space-2); align-items: center; margin-block: var(--space-4); }
	.search input[type='search'] { flex: 1 1 260px; }
	.check { display: inline-flex; gap: var(--space-1); align-items: center; }
	.facets { display: flex; flex-wrap: wrap; gap: var(--space-2); margin-bottom: var(--space-4); }
	.chip { padding: var(--space-1) var(--space-3); border-radius: var(--radius-pill); background: var(--color-primary-soft); color: var(--color-on-primary-soft); text-decoration: none; font-size: var(--text-xs); }
	.chip.on { font-weight: var(--weight-medium); }
	.pages { justify-content: center; margin-top: var(--space-6); align-items: center; }
</style>
