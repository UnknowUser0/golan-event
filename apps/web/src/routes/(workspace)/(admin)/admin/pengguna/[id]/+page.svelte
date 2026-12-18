<script lang="ts">
	import { enhance } from '$app/forms';
	import { goto } from '$app/navigation';
	import Icon from '@golan/ui/Icon.svelte';
	import Check from '@golan/ui/Check.svelte';
	import { formatShort } from '@golan/ui/format';
	let { data, form } = $props();
	const u = $derived(data.u);
	const held = $derived(u.roles ?? []);
	const assignable = $derived((data.roles ?? []).filter((r) => r.id !== 'user'));
	const when = (iso: string) => new Intl.DateTimeFormat('id-ID', { dateStyle: 'medium', timeStyle: 'short', timeZone: 'Asia/Jakarta' }).format(new Date(iso));
	function back(e: MouseEvent) {
		e.preventDefault();
		if (history.length > 1) history.back();
		else goto('/admin/pengguna');
	}
	const roleName: Record<string, string> = { ROLE_OWNER: 'Pemilik', ROLE_FINANCE: 'Keuangan', ROLE_STAFF_CHECKIN: 'Petugas check-in' };
</script>

<svelte:head><title>{u.name || u.email} — Pengguna · Admin Golan Event</title></svelte:head>

<div class="bar"><a class="btn ghost" href="/admin/pengguna" onclick={back}><Icon name="arrow-left" size={18} /> Kembali</a></div>

<header class="who card">
	<span class="av" aria-hidden="true">{(u.name || u.email).slice(0, 1).toUpperCase()}</span>
	<div>
		<h1>{u.name || '(tanpa nama)'}</h1>
		<p class="muted">{u.email}</p>
	</div>
	<div class="badges">
		{#each held.filter((r) => r !== 'user') as r (r)}<span class="badge ok">{r}</span>{/each}
	</div>
</header>

<div class="split">
	<section class="card" aria-labelledby="h-info">
		<h2 id="h-info">Informasi akun</h2>
		<dl class="facts">
			<dt>ID</dt><dd class="mono">{u.id}</dd>
			<dt>Email</dt><dd>{u.email} <span class="badge {u.emailVerified ? 'ok' : 'urgent'}">{u.emailVerified ? 'Terverifikasi' : 'Belum terverifikasi'}</span></dd>
			<dt>WhatsApp</dt><dd>{#if u.phoneVerified}{u.phone} <span class="badge ok">Terverifikasi</span>{:else}<span class="muted">Belum diverifikasi</span>{/if}</dd>
			<dt>Onboarding</dt><dd>{u.onboarded ? 'Selesai' : 'Belum selesai'}</dd>
			<dt>Terdaftar</dt><dd>{u.createdAt ? when(u.createdAt) : '–'}</dd>
		</dl>
	</section>

	<div class="col">
		<section class="card" aria-labelledby="h-roles">
			<h2 id="h-roles">Peran</h2>
			{#if data.roles}
				{#if form?.error}<p class="alert error" role="alert">{form.error}</p>{:else if form?.ok}<p class="alert ok" role="status">Peran disimpan.</p>{/if}
				<form method="POST" action="?/roles" use:enhance class="roles">
					<p class="muted">Semua akun otomatis berperan Pengguna.</p>
					{#each assignable as r (r.id)}
						<Check name="role" value={r.id} checked={held.includes(r.id)}>{r.name} <span class="muted">· {r.description}</span></Check>
					{/each}
					<div class="row"><button class="btn">Simpan peran</button></div>
				</form>
			{:else}
				<p class="muted">Peran yang dipegang: {held.join(', ') || 'user'}. Mengubah peran memerlukan izin lebih tinggi.</p>
			{/if}
		</section>

		{#if data.orgs}
			<section class="card" aria-labelledby="h-org">
				<h2 id="h-org">Organisasi</h2>
				{#if data.orgs.length}
					<ul class="log">
						{#each data.orgs as o (o.id)}
							<li><a href="/o/{o.id}">{o.name}</a><span class="muted">{roleName[o.role] ?? 'Anggota'}</span></li>
						{/each}
					</ul>
				{:else}
					<p class="muted">Belum tergabung di organisasi mana pun.</p>
				{/if}
			</section>
		{/if}

		{#if data.audit}
			<section class="card" aria-labelledby="h-act">
				<h2 id="h-act">Riwayat tindakan admin</h2>
				{#if data.audit.length}
					<ul class="log">
						{#each data.audit as e (e.id)}
							<li><code>{e.action}</code><span class="muted">oleh {e.actorEmail || e.actorId}</span><time datetime={e.at}>{formatShort(e.at)}</time></li>
						{/each}
					</ul>
					<a href="/admin/audit?{new URLSearchParams({ target: u.id })}">Lihat semua di log audit</a>
				{:else}
					<p class="muted">Belum ada tindakan admin pada akun ini.</p>
				{/if}
			</section>
		{/if}
	</div>
</div>

<style>
	.who { display: flex; align-items: center; gap: var(--space-4); flex-wrap: wrap; }
	.who h1 { margin: 0; font-size: var(--text-xl, 1.5rem); }
	.who p { margin: 0; }
	.badges { margin-left: auto; display: flex; gap: var(--space-2); flex-wrap: wrap; }
	.av { display: grid; place-items: center; width: 64px; height: 64px; border-radius: 50%; background: var(--merah-muda); color: var(--tinta); font-family: var(--font-display); font-weight: var(--weight-extrabold); font-size: 1.6rem; flex: none; }
	h2 { margin-top: 0; }
	.facts { display: grid; grid-template-columns: max-content 1fr; gap: var(--space-3) var(--space-4); margin: 0; }
	.facts dt { color: var(--color-text-muted); }
	.facts dd { margin: 0; min-width: 0; overflow-wrap: anywhere; }
	.mono { font-family: ui-monospace, monospace; font-size: var(--text-xs); }
	.roles { display: grid; gap: var(--space-1); }
	.roles p { margin: 0 0 var(--space-2); }
	.log { list-style: none; margin: 0 0 var(--space-3); padding: 0; display: grid; gap: var(--space-3); }
	.log li { display: grid; gap: 2px; }
	.log time { color: var(--color-text-muted); font-size: var(--text-xs); }
</style>
