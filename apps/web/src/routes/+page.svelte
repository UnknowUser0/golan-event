<script lang="ts">
	import EventCard from '#lib/components/EventCard.svelte';
	let { data } = $props();
</script>

<svelte:head><title>Golan Event — Temukan acara seru</title></svelte:head>

<section class="hero">
	<h1>Temukan acara seru di dekatmu</h1>
	<form class="row" method="GET" action="/cari" role="search">
		<label class="sr-only" for="q">Cari acara</label>
		<input id="q" name="q" type="search" placeholder="Konser, workshop, atau kota" maxlength="200" />
		<button class="btn">Cari</button>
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
	.hero { padding-block: var(--space-8); }
	.hero form { max-width: 520px; flex-wrap: nowrap; }
</style>
