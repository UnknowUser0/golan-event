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

<div class={owner ? 'split' : ''}>
	<section class="card">
		<h2>Anggota ({data.members.length})</h2>
		{#each data.members as m (m.userId)}
			<article class="person">
				<span class="av" aria-hidden="true"><Icon name="user" size={22} /></span>
				<div class="who">
					<strong>{m.name || m.email}</strong>
					<span class="muted">{m.email}</span>
				</div>
				<span class="badge">{roleName[m.role]}</span>
				{#if owner}
					<form method="POST" action="?/removeMember" use:enhance>
						<input type="hidden" name="userId" value={m.userId} />
						<button class="btn danger sm" aria-label="Keluarkan {m.name || m.email}"><Icon name="trash" size={16} /> Keluarkan</button>
					</form>
				{/if}
			</article>
		{/each}
	</section>

	{#if owner}
		<section class="card">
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
</div>

<style>
	h2 { font-size: var(--text-lg); }
	.person { display: flex; flex-wrap: wrap; align-items: center; gap: var(--space-3); padding: var(--space-3); margin-top: var(--space-3); border: 2px solid var(--color-text); border-radius: 16px; box-shadow: 3px 4px 0 var(--color-text); background: var(--color-surface); }
	.av { width: 44px; height: 44px; border: 2px solid var(--color-text); border-radius: 50%; display: grid; place-items: center; background: var(--kuning); color: var(--tinta); flex: none; }
	.who { display: grid; gap: 2px; flex: 1 1 10rem; min-width: 0; }
	.who span { overflow: hidden; text-overflow: ellipsis; }
	.person form { margin: 0; }
	.cols { display: grid; gap: var(--space-3); }
	.cols .field { margin: 0; }
	.roles { margin: var(--space-4) 0 0; padding-left: var(--space-4); color: var(--color-text-muted); font-size: var(--text-xs); display: grid; gap: var(--space-1); }
</style>
