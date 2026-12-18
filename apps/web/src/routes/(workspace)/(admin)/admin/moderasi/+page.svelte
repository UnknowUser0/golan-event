<script lang="ts">
	import { confirmDialog } from '@golan/ui/confirm';
	import { enhance } from '$app/forms';
	import { formatShort } from '@golan/ui/format';
	import Pager from '@golan/ui/Pager.svelte';
	let { data, form } = $props();
	// The hidden list is loaded whole; show 10 at a time.
	const SIZE = 10;
	let page = $state(1);
	const pages = $derived(Math.max(1, Math.ceil(data.hidden.length / SIZE)));
	const shown = $derived(data.hidden.slice((Math.min(page, pages) - 1) * SIZE, Math.min(page, pages) * SIZE));
</script>

<svelte:head><title>Moderasi — Admin Golan Event</title></svelte:head>

<h1>Moderasi acara</h1>
<p class="muted">Acara yang disembunyikan hilang dari pencarian dan tidak bisa dibeli. Tiket yang sudah terjual tetap berlaku, dan dananya ditahan sampai acara ditayangkan lagi.</p>
{#if form?.error}<p class="alert error" role="alert">{form.error}</p>{:else if form?.ok}<p class="alert ok" role="status">Tersimpan.</p>{/if}

<section class="card">
	<h2>Sembunyikan acara</h2>
	<form method="POST" action="?/hide" use:enhance={async ({ cancel }) => { if (!(await confirmDialog('Sembunyikan acara ini dari pembeli?'))) cancel(); }}>
		<div class="field"><label for="event">Tautan atau ID acara</label><input id="event" name="event" required placeholder="https://…/acara/nama-acara" /></div>
		<div class="field">
			<label for="reason">Alasan (dilihat penyelenggara)</label>
			<textarea id="reason" name="reason" maxlength="500" rows="3" required></textarea>
		</div>
		<button class="btn danger">Sembunyikan</button>
	</form>
</section>

<section class="card">
	<h2>Sedang disembunyikan ({data.hidden.length})</h2>
	{#each shown as ev (ev.id)}
		<div class="item">
			<p><strong>{ev.title}</strong> · {formatShort(ev.startsAt, ev.timezone)}</p>
			<p class="muted">Alasan: {ev.moderationReason}</p>
			<form method="POST" action="?/restore" use:enhance>
				<input type="hidden" name="id" value={ev.id} />
				<button class="btn soft">Tayangkan lagi</button>
			</form>
		</div>
	{:else}
		<p class="muted">Tidak ada.</p>
	{/each}
	<Pager {page} {pages} onpage={(p) => (page = p)} total={data.hidden.length} label="Halaman acara disembunyikan" />
</section>

<style>
	.item { border-top: 1px solid var(--color-border); padding-block: var(--space-3); }
	.item p { margin-bottom: var(--space-1); }
</style>
