<script lang="ts">
	import EventCard from '#lib/components/EventCard.svelte';
	let { data } = $props();
</script>

<svelte:head><title>Golan Event — Temukan acara seru</title></svelte:head>

<section class="hero">
	<h1>Temukan acara seru di dekatmu</h1>
	<form class="row" method="GET">
		<label class="sr-only" for="kota">Kota</label>
		<input id="kota" name="kota" placeholder="Cari kota, misal Bandung" value={data.city} />
		<button class="btn">Cari</button>
	</form>
</section>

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
