<script lang="ts">
	import EventCard from '@golan/ui/EventCard.svelte';
	import Logo from '@golan/ui/Logo.svelte';
	let { data } = $props();
</script>

<svelte:head><title>Golan Event — Temukan acara seru</title></svelte:head>

<section class="hero-block hero">
	<div class="art" aria-hidden="true"><Logo size={360} word={false} /></div>
	<p class="chip kicker">Tiket acara tanpa drama</p>
	<h1>Temukan acara seru di dekatmu</h1>
	<p class="muted lead">Konser, workshop, festival. Antre adil, bayar QRIS, tiket langsung di ponsel.</p>
	<form class="search" method="GET" action="/cari" role="search">
		<label class="sr-only" for="q">Cari acara</label>
		<input id="q" name="q" type="search" placeholder="Konser, workshop, atau kota" maxlength="200" />
		<button class="btn sun">Cari</button>
	</form>
</section>

{#if data.forYou}
	{#await data.forYou then fy}
		{#if fy.hits.length}
			<section aria-labelledby="untukmu">
				<h2 id="untukmu">Untukmu</h2>
				<p class="muted">Mirip acara yang pernah kamu ikuti.</p>
				<div class="grid">
					{#each fy.hits as h (h.id)}
						<EventCard event={h} cover={fy.covers[h.coverMediaId]?.card} />
					{/each}
				</div>
			</section>
			<h2>Semua acara</h2>
		{/if}
	{/await}
{/if}

{#if data.events.length}
	<div class="grid">
		{#each data.events as ev (ev.id)}
			<EventCard event={ev} cover={data.covers[ev.coverMediaId]?.card} />
		{/each}
	</div>
	{#if data.next}
		<p><a class="btn soft" href="?{new URLSearchParams({ ...(data.city ? { kota: data.city } : {}), halaman: data.next })}">Lihat lebih banyak</a></p>
	{/if}
{:else}
	<div class="card"><p>Belum ada acara{data.city ? ` di ${data.city}` : ''}. Coba kota lain, atau cek lagi nanti.</p></div>
{/if}

<style>
	.hero { margin-block: var(--space-4) var(--space-8); padding: var(--space-8) var(--space-6); min-height: 300px; display: flex; flex-direction: column; justify-content: flex-end; }
	.hero > :not(.art) { position: relative; }
	.art { position: absolute; right: -90px; top: -70px; opacity: 0.95; pointer-events: none; }
	.kicker { align-self: flex-start; color: var(--tinta); background: var(--kuning); border: 0; }
	.hero h1 { color: var(--color-on-hero); font-size: clamp(2rem, 7vw, 3.5rem); max-width: 14ch; margin-top: var(--space-3); }
	.lead { max-width: 40ch; }
	.search { display: flex; gap: var(--space-2); max-width: 520px; }
	.search input { border-radius: var(--radius-pill); border: 0; padding-inline: var(--space-6); }
</style>
