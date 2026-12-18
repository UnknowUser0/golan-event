<script lang="ts">
	import { enhance } from '$app/forms';
	import { confirmDialog } from '@golan/ui/confirm';
	import Disclosure from '@golan/ui/Disclosure.svelte';
	import Pager from '@golan/ui/Pager.svelte';
	import Upload from '#lib/components/Upload.svelte';
	let { data, form } = $props();
	const size = 8;
	let page = $state(1);
	const pages = $derived(Math.max(1, Math.ceil(data.partners.length / size)));
	const shown = $derived(data.partners.slice((page - 1) * size, page * size));
	$effect(() => { if (page > pages) page = pages; });
</script>

<svelte:head><title>Mitra — Admin Golan Event</title></svelte:head>

<h1>Mitra</h1>
<p class="muted">Logo pihak yang bekerja sama langsung dengan Golan. Tampil di beranda, urut dari yang pertama ditambahkan.</p>
{#if form?.error}<p class="alert error" role="alert">{form.error}</p>{:else if form?.ok}<p class="alert ok" role="status">Tersimpan.</p>{/if}

<section class="card">
	<h2>Tambah mitra</h2>
	<form method="POST" action="?/create" use:enhance={() => async ({ update }) => update({ reset: false })} class="cols">
		<div class="field"><label for="n">Nama</label><input id="n" name="name" maxlength="80" required /></div>
		<div class="field"><label for="w">Situs web (opsional)</label><input id="w" name="websiteUrl" type="url" maxlength="300" placeholder="https://" /></div>
		<Upload name="logoMediaId" label="Logo (persegi atau lebar, latar bersih)" />
		<button class="btn">Tambah</button>
	</form>
</section>

<section class="card">
	<h2>Daftar mitra ({data.partners.length})</h2>
	{#each shown as p (p.id)}
		<Disclosure class="row-p">
			{#snippet title()}
				<span class="who">
					{#if data.logos[p.logoMediaId]?.card}<img src={data.logos[p.logoMediaId].card} alt="" width="40" height="40" />{/if}
					<strong>{p.name}</strong>
				</span>
			{/snippet}
			<form method="POST" action="?/update" use:enhance={() => async ({ update }) => update({ reset: false })} class="cols">
				<input type="hidden" name="id" value={p.id} />
				<div class="field"><label for="n-{p.id}">Nama</label><input id="n-{p.id}" name="name" maxlength="80" required value={p.name} /></div>
				<div class="field"><label for="w-{p.id}">Situs web</label><input id="w-{p.id}" name="websiteUrl" type="url" maxlength="300" value={p.websiteUrl ?? ''} /></div>
				<Upload name="logoMediaId" label="Logo" value={p.logoMediaId} preview={data.logos[p.logoMediaId]?.card ?? ''} />
				<button class="btn soft">Simpan</button>
			</form>
			<form method="POST" action="?/remove" use:enhance={async ({ cancel }) => { if (!(await confirmDialog(`Hapus mitra “${p.name}”? Logonya hilang dari beranda.`))) cancel(); }}>
				<input type="hidden" name="id" value={p.id} />
				<button class="btn danger">Hapus</button>
			</form>
		</Disclosure>
	{:else}
		<p class="muted">Belum ada mitra. Tambahkan yang pertama di atas.</p>
	{/each}
	{#if pages > 1}<Pager {page} {pages} onpage={(n) => (page = n)} label="Halaman mitra" />{/if}
</section>

<style>
	.cols { display: flex; flex-wrap: wrap; gap: var(--space-3); align-items: end; margin-block: var(--space-3); }
	.cols > :global(.field) { flex: 1 1 220px; margin: 0; }
	.cols > .btn { flex: none; }
	.who { display: inline-flex; align-items: center; gap: var(--space-3); }
	.who img { width: 40px; height: 40px; object-fit: contain; border-radius: 10px; background: var(--color-bg); }
	:global(.row-p) { border-top: 1px solid var(--color-border); padding-block: var(--space-3); }
</style>
