<script lang="ts">
	import { enhance } from '$app/forms';
	import { confirmDialog } from '@golan/ui/confirm';
	import Icon from '@golan/ui/Icon.svelte';
	import Pager from '@golan/ui/Pager.svelte';
	import { portal } from '@golan/ui/floating';
	import Upload from '#lib/components/Upload.svelte';
	import type { Partner } from '@golan/ui/types';
	let { data } = $props();
	const size = 12;
	let page = $state(1);
	const pages = $derived(Math.max(1, Math.ceil(data.partners.length / size)));
	const shown = $derived(data.partners.slice((page - 1) * size, page * size));
	$effect(() => { if (page > pages) page = pages; });

	// null: closed, 'new': add, a partner: edit
	let editing = $state<Partner | 'new' | null>(null);
	let busy = $state(false);
	let broken = $state<Record<string, boolean>>({});
	const logo = (p: Partner) => (broken[p.id] ? '' : (data.logos[p.logoMediaId]?.square ?? data.logos[p.logoMediaId]?.card ?? ''));
	const host = (u?: string) => { try { return u ? new URL(u).host.replace(/^www\./, '') : ''; } catch { return u ?? ''; } };
	const p = $derived(editing && editing !== 'new' ? editing : null);
</script>

<svelte:head><title>Mitra — Admin Golan Event</title></svelte:head>

<header class="head">
	<div>
		<h1>Mitra</h1>
		<p class="muted">Pihak yang bekerja sama langsung dengan Golan. Logonya tampil di beranda, urut dari yang pertama ditambahkan.</p>
	</div>
	<button type="button" class="btn" onclick={() => (editing = 'new')}><Icon name="plus" size={18} /> Tambah mitra</button>
</header>

{#if data.partners.length}
	<ul class="grid">
		{#each shown as x (x.id)}
			<li class="card tile">
				<div class="logo">
					{#if logo(x)}<img src={logo(x)} alt="" onerror={() => (broken[x.id] = true)} />{:else}<span class="ini" aria-hidden="true">{x.name.trim().charAt(0).toUpperCase()}</span>{/if}
				</div>
				<div class="info">
					<strong>{x.name}</strong>
					{#if x.websiteUrl}<a class="site" href={x.websiteUrl} target="_blank" rel="noopener noreferrer">{host(x.websiteUrl)}</a>{:else}<span class="muted">Tanpa situs web</span>{/if}
				</div>
				<div class="acts">
					<button type="button" class="btn soft" onclick={() => (editing = x)}>Ubah</button>
					<form method="POST" action="?/remove" use:enhance={async ({ cancel }) => { if (!(await confirmDialog(`Hapus mitra “${x.name}”? Logonya hilang dari beranda.`))) cancel(); }}>
						<input type="hidden" name="id" value={x.id} />
						<button class="btn danger" aria-label="Hapus {x.name}">Hapus</button>
					</form>
				</div>
			</li>
		{/each}
	</ul>
	{#if pages > 1}<Pager {page} {pages} onpage={(n) => (page = n)} label="Halaman mitra" />{/if}
{:else}
	<section class="card empty">
		<Icon name="building" size={36} />
		<h2>Belum ada mitra</h2>
		<p class="muted">Tambahkan logo mitra pertama agar tampil di beranda.</p>
		<button type="button" class="btn" onclick={() => (editing = 'new')}>Tambah mitra</button>
	</section>
{/if}

{#if editing}
	<div class="golan-modal" role="presentation" use:portal onkeydown={(e) => e.key === 'Escape' && (editing = null)} onpointerdown={(e) => e.target === e.currentTarget && (editing = null)}>
		<div class="golan-modal-box box" role="dialog" aria-modal="true" aria-label={p ? 'Ubah mitra' : 'Tambah mitra'}>
			<div class="top">
				<div>
					<h2>{p ? 'Ubah mitra' : 'Tambah mitra'}</h2>
					<p>{p ? 'Perubahan langsung tampil di beranda.' : 'Logonya tampil di beranda setelah disimpan.'}</p>
				</div>
				<button type="button" class="x" aria-label="Tutup" onclick={() => (editing = null)}><Icon name="x" size={18} /></button>
			</div>
			<form method="POST" action={p ? '?/update' : '?/create'} class="fm"
				use:enhance={() => { busy = true; return async ({ result, update }) => { await update({ reset: false }); busy = false; if (result.type === 'success') editing = null; }; }}>
				{#if p}<input type="hidden" name="id" value={p.id} />{/if}
				<div class="logo-side">
				<Upload name="logoMediaId" label="Logo" aspect={1} outWidth={512} value={p?.logoMediaId ?? ''} preview={p ? (data.logos[p.logoMediaId]?.square ?? data.logos[p.logoMediaId]?.card ?? '') : ''} />
				</div>
				<div class="text-side">
					<div class="field"><label for="n">Nama</label><input id="n" name="name" maxlength="80" required value={p?.name ?? ''} /></div>
					<div class="field"><label for="w">Situs web</label><input id="w" name="websiteUrl" type="url" maxlength="300" placeholder="https://" value={p?.websiteUrl ?? ''} /><small class="muted">Boleh dikosongkan.</small></div>
				</div>
				<div class="golan-modal-act">
					<button type="button" class="btn ghost" onclick={() => (editing = null)}>Batal</button>
					<button class="btn" disabled={busy}>{busy ? 'Menyimpan…' : p ? 'Simpan' : 'Tambah'}</button>
				</div>
			</form>
		</div>
	</div>
{/if}

<style>
	.head { display: flex; flex-wrap: wrap; align-items: flex-start; justify-content: space-between; gap: var(--space-4); margin-bottom: var(--space-4); }
	.head > div { flex: 1 1 24rem; min-width: 0; }
	.head h1 { margin: 0 0 var(--space-2); }
	.head p { margin: 0; }
	.head .btn { display: inline-flex; align-items: center; gap: var(--space-2); }
	.grid { list-style: none; margin: 0; padding: 0; display: grid; grid-template-columns: repeat(auto-fill, minmax(15rem, 1fr)); gap: var(--space-4); }
	.tile { display: grid; gap: var(--space-3); align-content: start; margin: 0; padding: var(--space-3); }
	.logo { display: grid; place-items: center; aspect-ratio: 1; border-radius: 14px; background: var(--color-surface); border: 2px solid var(--color-text); overflow: hidden; }
	.logo img { width: 100%; height: 100%; min-height: 0; object-fit: contain; }
	.ini { font: 800 2.5rem var(--font-display, inherit); color: var(--color-text-muted); }
	.info { display: grid; gap: 2px; min-width: 0; }
	.info strong { overflow-wrap: anywhere; }
	.site { color: var(--color-link); font-size: var(--text-sm); overflow-wrap: anywhere; }
	.acts { display: flex; gap: var(--space-2); }
	.acts > :global(*) { flex: 1; }
	.acts .btn { width: 100%; }
	.empty { display: grid; justify-items: center; gap: var(--space-3); padding: var(--space-8) var(--space-4); text-align: center; color: var(--color-text-muted); }
	.empty h2, .empty p { margin: 0; }
	.box { width: min(36rem, 100%); max-height: min(92dvh, 46rem); overflow-y: auto; overscroll-behavior: contain; display: grid; align-content: start; padding: 0; gap: 0; }
	.top { display: flex; align-items: flex-start; justify-content: space-between; gap: var(--space-3); padding: var(--space-4) var(--space-6); background: var(--kuning); color: var(--tinta); border-bottom: 3px solid var(--color-text); }
	.top h2 { margin: 0; font-size: var(--text-xl, 1.5rem); }
	.top p { margin: 2px 0 0; font-size: var(--text-sm); font-weight: var(--weight-regular, 400); color: inherit; opacity: 0.8; }
	.x { flex: none; width: 40px; height: 40px; display: grid; place-items: center; border: 2px solid var(--tinta); border-radius: 50%; background: var(--color-surface); color: var(--color-text); cursor: pointer; }
	.x:hover { background: var(--tinta); color: var(--kuning); }
	.fm { display: grid; grid-template-columns: minmax(0, 12rem) minmax(0, 1fr); gap: var(--space-4) var(--space-6); align-items: start; padding: var(--space-6); }
	.fm :global(.field) { margin: 0; }
	.text-side { display: grid; gap: var(--space-4); }
	.logo-side :global(img) { width: 100%; max-width: none; aspect-ratio: 1; object-fit: contain; background: var(--color-surface); border: 2px solid var(--color-text); }
	.fm :global(.golan-modal-act) { grid-column: 1 / -1; padding-top: var(--space-4); border-top: 2px dashed var(--color-border); }
	@media (max-width: 520px) { .fm { grid-template-columns: minmax(0, 1fr); } .logo-side { max-width: 14rem; } }
</style>
