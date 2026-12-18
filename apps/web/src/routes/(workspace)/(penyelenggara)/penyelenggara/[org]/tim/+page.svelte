<script lang="ts">
	import Select from '@golan/ui/Select.svelte';
	import { enhance } from '$app/forms';
	import Icon from '@golan/ui/Icon.svelte';
	let { data, form } = $props();
	const owner = $derived(data.role === 'ROLE_OWNER');
	const roleName: Record<string, string> = { ROLE_OWNER: 'Pemilik', ROLE_STAFF_CHECKIN: 'Staf check-in', ROLE_FINANCE: 'Keuangan' };
	const roleHint: Record<string, string> = {
		ROLE_OWNER: 'Mengelola semuanya: acara, tim, rekening, penarikan.',
		ROLE_FINANCE: 'Melihat saldo dan mengajukan penarikan.',
		ROLE_STAFF_CHECKIN: 'Memindai tiket di pintu masuk. Tidak melihat keuangan.'
	};
</script>

<svelte:head><title>Tim — {data.org.name}</title></svelte:head>

<h1>Tim {data.org.name}</h1>
{#if form?.error}<p class="alert error" role="alert">{form.error}</p>{/if}
{#if form?.ok}<p class="alert ok" role="status">Tersimpan.</p>{/if}

<div class="people">
	{#each data.members as m (m.userId)}
		<article class="card person">
			<span class="av" aria-hidden="true"><Icon name="user" size={22} /></span>
			<div class="who">
				<strong>{m.name || m.email}</strong>
				<span class="muted">{m.email}</span>
				<span class="badge">{roleName[m.role]}</span>
			</div>
			{#if owner}
				<form method="POST" action="?/removeMember" use:enhance>
					<input type="hidden" name="userId" value={m.userId} />
					<button class="btn danger sm" aria-label="Keluarkan {m.name || m.email}"><Icon name="trash" size={16} /> Keluarkan</button>
				</form>
			{/if}
		</article>
	{/each}
</div>

{#if owner}
	<section class="card add">
		<h2>Tambah anggota</h2>
		<p class="muted">Orang itu harus sudah pernah masuk ke Golan Event dengan akun Google.</p>
		<form method="POST" action="?/addMember" use:enhance class="cols">
			<div class="field"><label for="email">Email</label><input id="email" name="email" type="email" required maxlength="254" autocomplete="off" /></div>
			<div class="field">
				<label for="role">Peran</label>
				<Select id="role" name="role" value="ROLE_STAFF_CHECKIN" options={[{ value: 'ROLE_STAFF_CHECKIN', label: 'Staf check-in' }, { value: 'ROLE_FINANCE', label: 'Keuangan' }, { value: 'ROLE_OWNER', label: 'Pemilik' }]} />
			</div>
			<button class="btn"><Icon name="plus" size={18} /> Tambah</button>
		</form>
		<ul class="roles">
			{#each Object.entries(roleHint) as [k, v]}<li><strong>{roleName[k]}</strong> {v}</li>{/each}
		</ul>
	</section>
{/if}

<style>
	.people { display: grid; gap: var(--space-3); margin-block: var(--space-4); }
	.person { display: flex; align-items: center; gap: var(--space-4); flex-wrap: wrap; }
	.av { width: 48px; height: 48px; border-radius: 50%; display: grid; place-items: center; background: var(--kuning); color: var(--tinta); flex: none; }
	.who { display: grid; gap: 2px; flex: 1; min-width: 12rem; }
	.person form { margin: 0; }
	.add { max-width: 720px; }
	.cols { display: grid; gap: var(--space-3); grid-template-columns: 2fr 1fr auto; align-items: end; }
	.cols .field { margin: 0; }
	.roles { margin: var(--space-4) 0 0; padding-left: var(--space-4); color: var(--color-text-muted); font-size: var(--text-xs); }
	@media (max-width: 640px) { .cols { grid-template-columns: 1fr; } }
</style>
