<script lang="ts">
	import Icon from '@golan/ui/Icon.svelte';
	import Pager from '@golan/ui/Pager.svelte';
	import { formatShort } from '@golan/ui/format';
	let { data } = $props();
	const link = (t: string) => `?${new URLSearchParams({ ...(data.q ? { q: data.q } : {}), page: t })}`;
	const first = $derived(data.q ? `?${new URLSearchParams({ q: data.q })}` : '?');
	const roleName: Record<string, string> = { user: 'Pengguna', organizer: 'Penyelenggara', admin: 'Admin', super_admin: 'Super admin' };
</script>

<svelte:head><title>Pengguna — Admin Golan Event</title></svelte:head>

<h1>Pengguna</h1>
<p class="muted">Semua akun di platform. Cari lewat nama atau email, lalu buka satu akun untuk melihat detail dan mengatur perannya.</p>

<form method="GET" class="search" role="search">
	<Icon name="search" size={18} />
	<label class="sr-only" for="q">Cari pengguna</label>
	<input id="q" name="q" type="search" placeholder="Nama atau email" value={data.q} maxlength="100" autocomplete="off" />
	<button class="btn sm">Cari</button>
</form>

<div class="card tablewrap">
	<table>
		<thead><tr><th>Pengguna</th><th>Peran</th><th>Terdaftar</th></tr></thead>
		<tbody>
			{#each data.users as u (u.id)}
				<tr>
					<td>
						<a class="who" href="/admin/pengguna/{u.id}">
							<span class="av" aria-hidden="true">{(u.name || u.email).slice(0, 1).toUpperCase()}</span>
							<span><strong>{u.name || '(tanpa nama)'}</strong><small>{u.email}</small></span>
						</a>
					</td>
					<td><div class="roles">{#each u.roles?.filter((r) => r !== 'user') ?? [] as r (r)}<span class="badge ok">{roleName[r] ?? r}</span>{:else}<span class="muted">Pengguna</span>{/each}</div></td>
					<td class="when">{u.createdAt ? formatShort(u.createdAt) : '–'}</td>
				</tr>
			{:else}
				<tr><td colspan="3" class="muted">{data.q ? 'Tidak ada akun yang cocok.' : 'Belum ada akun.'}</td></tr>
			{/each}
		</tbody>
	</table>
</div>
<Pager next={data.next} nextHref={link} firstHref={data.page ? first : undefined} label="Halaman pengguna" />

<style>
	.search { display: flex; align-items: center; gap: var(--space-3); min-height: 52px; padding: 0 var(--space-2) 0 var(--space-4); border-radius: 999px; border: 1.5px solid var(--color-border); background: var(--color-surface); color: var(--color-text-muted); }
	.search:focus-within { border-color: var(--color-focus); }
	.search input { flex: 1; min-width: 0; border: 0; outline: 0; background: transparent; box-shadow: none; padding: 0; min-height: 0; color: var(--color-text); font: inherit; }
	.tablewrap { overflow-x: auto; padding: var(--space-2); }
	.who { display: flex; align-items: center; gap: var(--space-3); color: inherit; text-decoration: none; }
	.who span:last-child { display: grid; min-width: 0; }
	.who small { color: var(--color-text-muted); }
	.who:hover strong { text-decoration: underline; }
	.av { display: grid; place-items: center; width: 38px; height: 38px; border-radius: 50%; background: var(--merah-muda); color: var(--tinta); font-weight: var(--weight-extrabold); flex: none; }
	.roles { display: flex; flex-wrap: wrap; gap: var(--space-1); }
	.when { white-space: nowrap; }
</style>
