<script lang="ts">
	import { enhance } from '$app/forms';
	import EventCard from '@golan/ui/EventCard.svelte';
	import Icon from '@golan/ui/Icon.svelte';
	import Pager from '@golan/ui/Pager.svelte';
	let { data } = $props();
	// Up to 200 can be saved and all come in one call, so page them here.
	const SIZE = 12;
	let page = $state(1);
	const pages = $derived(Math.max(1, Math.ceil(data.events.length / SIZE)));
	const shown = $derived(data.events.slice((Math.min(page, pages) - 1) * SIZE, Math.min(page, pages) * SIZE));
</script>

<svelte:head><title>Acara tersimpan — Golan Event</title></svelte:head>

<h1>Acara tersimpan</h1>
<p class="muted">Kami ingatkan saat penjualan dibuka, tiket hampir habis, atau acara tinggal sehari lagi.</p>

{#if data.events.length}
	<div class="grid">
		{#each shown as e (e.id)}
			<div class="one">
				<EventCard event={e} cover={data.covers[e.coverMediaId]?.card} status={e.waitingRoom ? { label: e.lottery ? 'Antre, undian' : 'Antre', tone: 'good' } : null} />
				<form method="POST" action="?/hapus" use:enhance>
					<input type="hidden" name="eventId" value={e.id} />
					<button class="rm" aria-label="Hapus {e.title} dari tersimpan" title="Hapus dari tersimpan"><Icon name="x" size={16} /></button>
				</form>
			</div>
		{/each}
	</div>
	<Pager {page} {pages} onpage={(p) => (page = p)} total={data.events.length} label="Halaman acara tersimpan" />
{:else}
	<div class="card empty">
		<Icon name="star" size={32} />
		<p class="muted">Belum ada acara tersimpan. Simpan acara dari halamannya, dan kami ingatkan lebih dulu.</p>
		<a class="btn" href="/cari">Cari acara</a>
	</div>
{/if}

<style>
	.grid { display: grid; grid-template-columns: repeat(auto-fill, minmax(min(100%, 15rem), 1fr)); gap: var(--space-6) var(--space-5, 1.5rem); padding-top: var(--space-4); }
	.grid > .one:nth-child(4n+1) { --tilt: -1.6deg; --lift: 0px; }
	.grid > .one:nth-child(4n+2) { --tilt: 1.2deg; --lift: 14px; }
	.grid > .one:nth-child(4n+3) { --tilt: -0.8deg; --lift: 0px; }
	.grid > .one:nth-child(4n+4) { --tilt: 1.8deg; --lift: 8px; }
	.one { position: relative; }
	/* Sits on the photo corner, clear of the price sticker (top right) and the status chip (top left). */
	.rm { position: absolute; right: 18px; bottom: 96px; z-index: 2; width: 34px; height: 34px; display: grid; place-items: center; border: 2px solid var(--color-text); border-radius: 50%; background: var(--color-surface); color: var(--color-text); cursor: pointer; transition: background var(--duration-fast), scale var(--duration-fast); }
	.rm:hover, .rm:focus-visible { background: var(--merah-muda); scale: 1.08; }
	.empty { display: grid; justify-items: center; gap: var(--space-3); padding: var(--space-8) var(--space-4); text-align: center; color: var(--color-text-muted); margin-top: var(--space-4); }
	.empty p { margin: 0; }
</style>
