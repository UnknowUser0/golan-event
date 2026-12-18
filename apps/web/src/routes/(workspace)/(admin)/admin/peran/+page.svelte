<script lang="ts">
	import { enhance } from '$app/forms';
	import Check from '@golan/ui/Check.svelte';
	import Disclosure from '@golan/ui/Disclosure.svelte';
	import Pager from '@golan/ui/Pager.svelte';
	import { confirmDialog } from '@golan/ui/confirm';
	let { data, form } = $props();
	const assignable = $derived(data.roles.filter((r) => r.id !== 'user'));
</script>

<svelte:head><title>Peran dan izin — Admin Golan Event</title></svelte:head>

<h1>Peran dan izin</h1>
<p class="muted">
	Peran menentukan apa yang boleh dilakukan di platform. Super admin selalu boleh semuanya dan tidak bisa diubah, jadi tidak ada cara mengunci semua orang.
	Semua akun otomatis berperan Pengguna.
</p>
{#if form?.error}<p class="alert error" role="alert">{form.error}</p>{:else if form?.ok}<p class="alert ok" role="status">Tersimpan.</p>{/if}

<section class="card">
	<h2>Peran ({data.roles.length})</h2>
	{#each data.roles as r (r.id)}
		<Disclosure>
			{#snippet title()}<strong>{r.name}</strong> <span class="muted">· {r.id} · {r.members} pemegang{r.system ? ' · bawaan' : ''}</span>{/snippet}
			{#if r.id === 'super_admin'}
				<p class="muted">{r.description} Tidak bisa diubah atau dihapus.</p>
			{:else}
				<form method="POST" action="?/save" use:enhance class="stack">
					<input type="hidden" name="id" value={r.id} />
					<div class="cols">
						<div class="field"><label for="n-{r.id}">Nama</label><input id="n-{r.id}" name="name" required maxlength="60" value={r.name} /></div>
						<div class="field"><label for="d-{r.id}">Keterangan</label><input id="d-{r.id}" name="description" maxlength="200" value={r.description} /></div>
					</div>
					<div class="perms">
						{#each data.catalog as p (p.id)}
							<Check name="perm" value={p.id} checked={r.permissions.includes(p.id)}>{p.description} <span class="muted">({p.id})</span></Check>
						{/each}
					</div>
					<div class="row"><button class="btn">Simpan</button></div>
				</form>
				{#if !r.system}
					<form method="POST" action="?/remove" use:enhance={async ({ cancel }) => { if (!(await confirmDialog(`Hapus peran ${r.name}?`))) cancel(); }}>
						<input type="hidden" name="id" value={r.id} />
						<button class="btn danger" disabled={r.members > 0}>Hapus peran</button>
						{#if r.members > 0}<span class="hint">Masih dipegang {r.members} orang.</span>{/if}
					</form>
				{/if}
			{/if}
		</Disclosure>
	{/each}
	<Disclosure title="Tambah peran">
		<form method="POST" action="?/save" use:enhance class="stack">
			<div class="cols">
				<div class="field"><label for="n-id">Kode (huruf kecil, angka, _)</label><input id="n-id" name="id" required data-filter="bank" maxlength="32" placeholder="mis. auditor" /></div>
				<div class="field"><label for="n-name">Nama</label><input id="n-name" name="name" required maxlength="60" /></div>
			</div>
			<div class="field"><label for="n-desc">Keterangan</label><input id="n-desc" name="description" maxlength="200" /></div>
			<div class="perms">
				{#each data.catalog as p (p.id)}
					<Check name="perm" value={p.id}>{p.description} <span class="muted">({p.id})</span></Check>
				{/each}
			</div>
			<div class="row"><button class="btn">Buat peran</button></div>
		</form>
	</Disclosure>
</section>

<section class="card">
	<h2>Pemegang peran</h2>
	<form method="GET" class="row">
		<label class="sr-only" for="q">Cari</label>
		<input id="q" name="q" placeholder="Cari email atau nama" value={data.q} />
		<button class="btn soft">Cari</button>
	</form>
	{#each data.users as u (u.id)}
		<form method="POST" action="?/assign" use:enhance class="user">
			<input type="hidden" name="userId" value={u.id} />
			<div class="who"><a href="/admin/pengguna/{u.id}"><strong>{u.name || u.email}</strong></a><span class="muted">{u.email}</span></div>
			<div class="chips">
				{#each assignable as r (r.id)}
					<Check name="role" value={r.id} checked={u.roles.includes(r.id)}>{r.name}</Check>
				{/each}
			</div>
			<button class="btn soft sm">Simpan</button>
		</form>
	{:else}
		<p class="muted">Tidak ada pengguna.</p>
	{/each}
	<Pager next={data.next} nextHref={(t) => `?${new URLSearchParams({ ...(data.q ? { q: data.q } : {}), page: t })}`} firstHref={data.page ? `?${new URLSearchParams(data.q ? { q: data.q } : {})}` : undefined} label="Halaman pemegang peran" />
</section>

<style>
	.cols { display: grid; gap: var(--space-3); grid-template-columns: repeat(auto-fit, minmax(220px, 1fr)); }
	.perms { display: grid; gap: 0; grid-template-columns: repeat(auto-fit, minmax(280px, 1fr)); margin-block: var(--space-3); }
	.user { display: grid; gap: var(--space-2) var(--space-4); grid-template-columns: minmax(180px, 1fr) 2fr auto; align-items: center; border-top: 1px solid var(--color-border); padding-block: var(--space-3); }
	.who { display: grid; min-width: 0; overflow-wrap: anywhere; }
	.chips { display: flex; flex-wrap: wrap; gap: var(--space-1) var(--space-4); }
	@media (max-width: 720px) { .user { grid-template-columns: 1fr; } }
</style>
