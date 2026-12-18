<script lang="ts">
	import { enhance } from '$app/forms';
	import Icon from '@golan/ui/Icon.svelte';
	import { confirmDialog } from '@golan/ui/confirm';
	import Upload from '#lib/components/Upload.svelte';
	let { data, form } = $props();
	const me = $derived(data.me!);
	const initial = $derived((me.name || me.email || '?').trim().charAt(0).toUpperCase());
	const kind = $derived(me.roles?.some((r) => r === 'admin' || r === 'super_admin') ? 'Staf platform' : 'Pengguna');
</script>

<svelte:head><title>Profil — Golan Event</title></svelte:head>

<section class="card top">
	<div class="banner" style:background-image={data.banner ? `url(${data.banner})` : undefined}></div>
	<div class="who">
		<span class="av">{#if data.avatar}<img src={data.avatar} alt="" />{:else}{initial}{/if}</span>
		<div><h1>{me.name}</h1><p class="muted">{me.email} · {kind}</p></div>
	</div>
</section>

{#if form?.error}<p class="alert error" role="alert">{form.error}</p>{/if}
{#if form?.ok}<p class="alert ok" role="status">{form.ok}</p>{/if}

<div class="split">
<form method="POST" action="?/save" use:enhance class="card stack">
	<h2>Tampilan profil</h2>
	<label><span>Nama tampilan</span><input name="displayName" required minlength="2" maxlength="60" value={me.name} data-filter="name" /></label>
	<Upload name="avatarMediaId" label="Foto profil" value={me.avatarMediaId ?? ''} preview={data.avatar} />
	<Upload name="bannerMediaId" label="Banner" value={me.bannerMediaId ?? ''} preview={data.banner} />
	<div><button class="btn primary">Simpan</button></div>
</form>

<section class="card stack">
	<h2>Nomor WhatsApp</h2>
	{#if me.phoneVerified}
		<p><Icon name="check" size={16} /> Terverifikasi: <strong>{me.phone}</strong></p>
	{/if}
	{#if form?.sent}
		<form method="POST" action="?/confirmCode" use:enhance class="stack">
			<label><span>Kode 6 digit dari WhatsApp</span><input name="code" required inputmode="numeric" autocomplete="one-time-code" maxlength="6" data-filter="digits" /></label>
			<div><button class="btn primary">Verifikasi</button></div>
		</form>
	{/if}
	<form method="POST" action="?/sendCode" use:enhance class="stack">
		<label><span>{me.phoneVerified ? 'Ganti nomor' : 'Nomor WhatsApp'}</span><input name="phone" required inputmode="tel" maxlength="16" placeholder="0812 3456 7890" data-filter="phone" value={form?.phone ?? ''} /></label>
		<div><button class="btn">Kirim kode</button></div>
	</form>
</section>

<section class="card stack">
	<h2>Data dan akun</h2>
	<p class="muted">Unduh salinan data yang kami simpan tentangmu (profil, pesanan, tiket, acara tersimpan). Menghapus akun mengosongkan profilmu dan menutup loginmu. Riwayat pesanan tetap ada tanpa namamu, karena dibutuhkan untuk pembukuan.</p>
	<div class="acts">
		<a class="btn soft" href="/profil/data.json" download>Unduh data saya</a>
		<form method="POST" action="?/hapus" use:enhance={async ({ cancel }) => { if (!(await confirmDialog('Hapus akunmu? Tiket yang belum dipakai tidak bisa dipulihkan.'))) cancel(); }}>
			<button class="btn danger">Hapus akun</button>
		</form>
	</div>
</section>
</div>

<style>
	.acts { display: flex; flex-wrap: wrap; gap: var(--space-3); }
	.top { padding: 0; overflow: hidden; }
	.banner { height: 160px; background: var(--color-blue, #1538d6) center / cover; }
	.who { display: flex; gap: var(--space-4); align-items: center; padding: var(--space-4); margin-top: -40px; }
	.av { width: 80px; height: 80px; border-radius: 50%; display: grid; place-items: center; overflow: hidden; flex: none; font: 700 2rem var(--font-display, inherit); background: var(--color-sun, #f5b700); color: #0e1330; border: 4px solid var(--color-surface); }
	.av img { width: 100%; height: 100%; object-fit: cover; }
	.stack { display: grid; gap: var(--space-3); }
	label { display: grid; gap: var(--space-2); }
</style>
