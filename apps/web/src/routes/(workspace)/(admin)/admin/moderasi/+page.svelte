<script lang="ts">
	import { confirmDialog } from '@golan/ui/confirm';
	import { enhance } from '$app/forms';
	import { formatShort } from '@golan/ui/format';
	import Icon from '@golan/ui/Icon.svelte';
	import Pager from '@golan/ui/Pager.svelte';
	import { portal } from '@golan/ui/floating';
	import EventPicker, { type EventPick } from '#lib/components/EventPicker.svelte';
	let { data } = $props();
	// The hidden list is loaded whole; show 10 at a time.
	const SIZE = 10;
	let page = $state(1);
	const pages = $derived(Math.max(1, Math.ceil(data.hidden.length / SIZE)));
	const shown = $derived(data.hidden.slice((Math.min(page, pages) - 1) * SIZE, Math.min(page, pages) * SIZE));
	let adding = $state(false);
	let picking = $state(false);
	let chosen = $state<EventPick | null>(null);
	let reason = $state('');
	let busy = $state(false);
	const close = () => { adding = false; chosen = null; reason = ''; };
</script>

<svelte:head><title>Moderasi — Admin Golan Event</title></svelte:head>

<header class="head">
	<div>
		<h1>Moderasi acara</h1>
		<p class="muted">Acara yang disembunyikan hilang dari pencarian dan tidak bisa dibeli. Tiket yang sudah terjual tetap berlaku, dan dananya ditahan sampai acara ditayangkan lagi.</p>
	</div>
	<button type="button" class="btn danger" onclick={() => (adding = true)}><Icon name="shield" size={18} /> Sembunyikan acara</button>
</header>

<section>
	<h2>Sedang disembunyikan ({data.hidden.length})</h2>
	{#if data.hidden.length}
		<ul class="list">
			{#each shown as ev (ev.id)}
				<li class="card item">
					<div class="info">
						<strong>{ev.title}</strong>
						<span class="muted">{formatShort(ev.startsAt, ev.timezone)}</span>
						<p class="why"><Icon name="alert" size={15} /> {ev.moderationReason}</p>
					</div>
					<form method="POST" action="?/restore" use:enhance>
						<input type="hidden" name="id" value={ev.id} />
						<button class="btn soft">Tayangkan lagi</button>
					</form>
				</li>
			{/each}
		</ul>
		<Pager {page} {pages} onpage={(p) => (page = p)} total={data.hidden.length} label="Halaman acara disembunyikan" />
	{:else}
		<div class="card empty"><Icon name="shield" size={32} /><p class="muted">Tidak ada acara yang disembunyikan.</p></div>
	{/if}
</section>

{#if adding}
	<div class="golan-modal" role="presentation" use:portal onkeydown={(e) => e.key === 'Escape' && !picking && close()} onpointerdown={(e) => e.target === e.currentTarget && close()}>
		<div class="golan-modal-box box" role="dialog" aria-modal="true" aria-label="Sembunyikan acara">
			<div class="top">
				<h2>Sembunyikan acara</h2>
				<button type="button" class="x" aria-label="Tutup" onclick={close}><Icon name="x" size={18} /></button>
			</div>
			<form method="POST" action="?/hide" class="fm"
				use:enhance={async ({ cancel }) => {
					if (!(await confirmDialog(`Sembunyikan “${chosen?.title}” dari pembeli?`))) return cancel();
					busy = true;
					return async ({ result, update }) => { await update({ reset: false }); busy = false; if (result.type === 'success') close(); };
				}}>
				<input type="hidden" name="event" value={chosen?.id ?? ''} />
				<div class="field">
					<span class="lbl" id="ev-l">Acara</span>
					<button type="button" class="chosen" class:empty={!chosen} aria-labelledby="ev-l" onclick={() => (picking = true)}>
						{#if chosen}
							<span class="cov" style:background-image={chosen.cover ? `url(${chosen.cover})` : undefined}></span>
							<span class="t"><strong>{chosen.title}</strong><small class="muted">{formatShort(chosen.startsAt, chosen.timezone)} · {chosen.city || 'Online'}</small></span>
							<span class="chg">Ganti</span>
						{:else}
							<Icon name="search" size={20} /><span class="t"><strong>Pilih acara</strong><small class="muted">Cari dari acara yang sedang tayang</small></span>
						{/if}
					</button>
				</div>
				<div class="field">
					<label for="reason">Alasan (dilihat penyelenggara)</label>
					<textarea id="reason" name="reason" maxlength="500" rows="3" required bind:value={reason}></textarea>
				</div>
				<div class="golan-modal-act">
					<button type="button" class="btn ghost" onclick={close}>Batal</button>
					<button class="btn danger" disabled={!chosen || !reason.trim() || busy}>{busy ? 'Memproses…' : 'Sembunyikan'}</button>
				</div>
			</form>
		</div>
	</div>
{/if}

{#if picking}
	<EventPicker onPick={(e) => { chosen = e; picking = false; }} onCancel={() => (picking = false)} />
{/if}

<style>
	.head { display: flex; flex-wrap: wrap; align-items: flex-start; justify-content: space-between; gap: var(--space-4); margin-bottom: var(--space-4); }
	.head > div { flex: 1 1 24rem; min-width: 0; }
	.head h1 { margin: 0 0 var(--space-2); }
	.head p { margin: 0; }
	.head .btn { display: inline-flex; align-items: center; gap: var(--space-2); }
	.list { list-style: none; margin: 0 0 var(--space-3); padding: 0; display: grid; gap: var(--space-3); }
	.item { margin: 0; display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: var(--space-3); }
	.info { display: grid; gap: 2px; min-width: 0; flex: 1 1 18rem; }
	.why { margin: var(--space-1) 0 0; display: flex; gap: var(--space-2); align-items: flex-start; color: var(--color-urgent-text); overflow-wrap: anywhere; }
	.why :global(svg) { flex: none; margin-top: 3px; }
	.empty { display: grid; justify-items: center; gap: var(--space-2); padding: var(--space-8) var(--space-4); color: var(--color-text-muted); text-align: center; }
	.empty p { margin: 0; }
	.box { width: min(30rem, 100%); max-height: min(92dvh, 46rem); overflow-y: auto; overscroll-behavior: contain; display: grid; gap: var(--space-3); align-content: start; padding: var(--space-4); }
	.top { display: flex; align-items: center; justify-content: space-between; gap: var(--space-3); }
	.top h2 { margin: 0; font-size: var(--text-lg); }
	.x { width: 40px; height: 40px; display: grid; place-items: center; border: 0; border-radius: 50%; background: var(--color-primary-soft); color: var(--color-on-primary-soft); cursor: pointer; }
	.fm { display: grid; gap: var(--space-3); }
	.fm :global(.field) { margin: 0; }
	.lbl { display: block; font-weight: var(--weight-bold); margin-bottom: var(--space-1); }
	.chosen { width: 100%; display: flex; align-items: center; gap: var(--space-3); padding: var(--space-2) var(--space-3); border: 2px solid var(--color-border); border-radius: var(--radius); background: var(--color-surface); color: inherit; font: inherit; text-align: left; cursor: pointer; }
	.chosen:hover, .chosen:focus-visible { border-color: var(--color-text); }
	.chosen.empty { border-style: dashed; min-height: 64px; }
	.chosen .t { display: grid; gap: 2px; min-width: 0; flex: 1; }
	.chosen .t strong, .chosen .t small { overflow-wrap: anywhere; }
	.chosen .cov { width: 72px; aspect-ratio: 16 / 9; flex: none; border-radius: 8px; background: var(--color-primary-soft) center / cover; }
	.chg { font-weight: var(--weight-bold); color: var(--color-link); }
</style>
