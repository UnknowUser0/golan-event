<script lang="ts">
	import { enhance } from '$app/forms';
	import { formatDate, formatTime } from '@golan/ui/format';
	import Icon from '@golan/ui/Icon.svelte';
	let { data, form } = $props();
</script>

<svelte:head><title>Acara tersimpan — Golan Event</title></svelte:head>

<h1>Acara tersimpan</h1>
{#if form?.error}<p class="alert error" role="alert">{form.error}</p>{/if}

<section class="card">
	{#each data.events as e (e.id)}
		{@const tz = e.timezone || 'Asia/Jakarta'}
		<div class="item">
			<div>
				<a href="/acara/{e.slug || e.id}"><strong>{e.title}</strong></a>
				<p class="muted">{formatDate(e.startsAt, tz)}, {formatTime(e.startsAt, tz)}{#if e.venue?.city} · {e.venue.city}{/if}</p>
				{#if e.waitingRoom}<span class="badge info">{e.lottery ? 'Antre dengan undian' : 'Antre, siapa cepat dia dapat'}</span>{/if}
			</div>
			<form method="POST" action="?/hapus" use:enhance>
				<input type="hidden" name="eventId" value={e.id} />
				<button class="btn ghost" aria-label="Hapus {e.title} dari tersimpan"><Icon name="x" size={18} /> Hapus</button>
			</form>
		</div>
	{:else}
		<p class="muted">Belum ada acara tersimpan. Simpan acara dari halamannya, dan kami ingatkan saat penjualan dibuka, tiket hampir habis, atau acara tinggal sehari lagi.</p>
		<a class="btn" href="/cari">Cari acara</a>
	{/each}
</section>

<style>
	.item { display: flex; align-items: center; justify-content: space-between; gap: var(--space-3); padding-block: var(--space-3); }
	.item + .item { border-top: 1px solid var(--color-border); }
	.item p { margin: 0; }
	.item a { color: inherit; text-decoration: none; }
	.item a:hover { text-decoration: underline; }
</style>
