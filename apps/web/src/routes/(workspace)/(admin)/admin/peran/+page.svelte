<script lang="ts">
	import { enhance } from '$app/forms';
	import Check from '@golan/ui/Check.svelte';
	import Icon from '@golan/ui/Icon.svelte';
	import { confirmDialog } from '@golan/ui/confirm';
	let { data, form } = $props();

	const role = $derived(data.roles.find((r) => r.id === data.selected));
	const fresh = $derived(data.selected === 'baru');
	// The permission catalog grouped by area (the part before the dot in "users.read").
	const area: Record<string, string> = { users: 'Pengguna', audit: 'Audit', org: 'Organisasi', moderation: 'Moderasi', payout: 'Pencairan', fee: 'Biaya', media: 'Dokumen', roles: 'Peran' };
	const groups = $derived(
		Object.entries(Object.groupBy(data.catalog, (p) => p.id.split('.')[0])).map(([k, items]) => ({ key: k, label: area[k] ?? k, items: items ?? [] }))
	);
	// What is ticked in the editor; reset whenever another role is opened.
	let sel = $state<string[]>([]);
	$effect(() => { sel = [...(role?.permissions ?? [])]; });
	const flip = (id: string, on: boolean) => (sel = on ? [...new Set([...sel, id])] : sel.filter((x) => x !== id));
	const allOn = (ids: string[]) => ids.every((id) => sel.includes(id));
	const setAll = (ids: string[], on: boolean) => (sel = on ? [...new Set([...sel, ...ids])] : sel.filter((x) => !ids.includes(x)));
</script>

<svelte:head><title>Peran dan izin — Admin Golan Event</title></svelte:head>

<h1>Peran dan izin</h1>
<p class="muted">Peran adalah kumpulan izin. Buat atau ubah peran di sini, lalu berikan ke orang lewat halaman <a href="/admin/pengguna">Pengguna</a>. Super admin selalu boleh semuanya dan tidak bisa diubah. Semua akun otomatis berperan Pengguna.</p>

<div class="split">
	<nav class="list" aria-label="Daftar peran">
		{#each data.roles as r (r.id)}
			<a href="?peran={r.id}" aria-current={r.id === data.selected ? 'page' : undefined}>
				<strong>{r.name}</strong>
				<small>{r.id === 'super_admin' ? 'Semua izin' : `${r.permissions.length} izin`} · {r.members} pemegang</small>
			</a>
		{/each}
		<a class="new" href="?peran=baru" aria-current={fresh ? 'page' : undefined}><Icon name="plus" size={18} /> Peran baru</a>
	</nav>

	<section class="card editor" aria-labelledby="h-edit">
		{#if role?.id === 'super_admin'}
			<h2 id="h-edit">{role.name}</h2>
			<p class="muted">{role.description} Tidak bisa diubah atau dihapus.</p>
		{:else if role || fresh}
			<h2 id="h-edit">{fresh ? 'Peran baru' : role?.name}</h2>
			<form method="POST" action="?/save" use:enhance={() => async ({ update }) => update({ reset: false })} class="stack">
				{#if fresh}
					<div class="field"><label for="r-id">Kode (huruf kecil, angka, _)</label><input id="r-id" name="id" required data-filter="bank" maxlength="32" placeholder="mis. auditor" /></div>
				{:else}
					<input type="hidden" name="id" value={role?.id} />
				{/if}
				<div class="cols">
					<div class="field"><label for="r-name">Nama</label><input id="r-name" name="name" required maxlength="60" value={role?.name ?? ''} /></div>
					<div class="field"><label for="r-desc">Keterangan</label><input id="r-desc" name="description" maxlength="200" value={role?.description ?? ''} /></div>
				</div>

				<div class="groups">
					{#each groups as g (g.key)}
						{@const ids = g.items.map((p) => p.id)}
						<fieldset>
							<legend>{g.label}</legend>
							<button type="button" class="all" onclick={() => setAll(ids, !allOn(ids))}>{allOn(ids) ? 'Kosongkan' : 'Pilih semua'}</button>
							{#each g.items as p (p.id)}
								<Check name="perm" value={p.id} checked={sel.includes(p.id)} onchange={(c) => flip(p.id, c)}>{p.description}</Check>
							{/each}
						</fieldset>
					{/each}
				</div>

				<div class="row"><button class="btn">{fresh ? 'Buat peran' : 'Simpan'}</button><span class="hint">{sel.length} izin dipilih</span></div>
			</form>

			{#if role && !role.system}
				<form method="POST" action="?/remove" use:enhance={async ({ cancel }) => { if (!(await confirmDialog(`Hapus peran ${role.name}?`))) cancel(); }}>
					<input type="hidden" name="id" value={role.id} />
					<button class="btn danger" disabled={role.members > 0}>Hapus peran</button>
					{#if role.members > 0}<span class="hint">Masih dipegang {role.members} orang. Lepas dulu dari halaman Pengguna.</span>{/if}
				</form>
			{/if}
		{:else}
			<p class="muted">Belum ada peran.</p>
		{/if}
	</section>
</div>

<style>
	.split { display: grid; grid-template-columns: minmax(220px, 280px) minmax(0, 1fr); gap: var(--space-4); align-items: stretch; }
	.list { display: grid; gap: var(--space-2); align-content: start; padding: var(--space-3); border: 1.5px solid var(--color-border); border-radius: 20px; background: var(--color-bg); }
	.list a { display: grid; gap: 2px; padding: var(--space-3) var(--space-4); border: 2px solid transparent; border-radius: 14px; color: var(--color-text); text-decoration: none; }
	.list a:hover { background: var(--color-primary-soft); }
	.list a[aria-current='page'] { background: var(--kuning); color: var(--tinta); border-color: var(--color-text); box-shadow: 3px 3px 0 var(--color-text); }
	.list small { color: inherit; opacity: 0.7; }
	.list .new { display: flex; align-items: center; gap: var(--space-2); font-weight: var(--weight-bold); border: 2px dashed var(--color-border); background: transparent; }
	.editor h2 { margin-top: 0; }
	.cols { display: flex; flex-wrap: wrap; gap: var(--space-3); }
	.cols > :global(.field) { flex: 1 1 220px; margin: 0; }
	.groups { display: flex; flex-wrap: wrap; gap: var(--space-3); }
	/* Groups grow to fill each row, so the last row never leaves a hole. */
	fieldset { flex: 1 1 260px; display: grid; gap: 0; margin: 0; padding: var(--space-3) var(--space-4); border: 1.5px solid var(--color-border); border-radius: 16px; background: var(--color-surface); min-width: 0; }
	legend { font-weight: var(--weight-bold); padding-inline: var(--space-2); }
	.all { justify-self: end; background: none; border: 0; color: var(--color-primary); font: inherit; font-size: var(--text-xs); font-weight: var(--weight-bold); cursor: pointer; padding: 0; min-height: 32px; }
	.all:focus-visible { outline: 3px solid var(--color-focus); border-radius: 6px; }
	@media (max-width: 860px) { .split { grid-template-columns: minmax(0, 1fr); } }
</style>
