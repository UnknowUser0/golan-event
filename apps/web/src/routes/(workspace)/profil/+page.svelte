<script lang="ts">
	import { enhance } from '$app/forms';
	import Icon from '@golan/ui/Icon.svelte';
	import { confirmDialog } from '@golan/ui/confirm';
	import { toast } from '@golan/ui/toast';
	import DateTime from '@golan/ui/DateTime.svelte';
	import Select from '@golan/ui/Select.svelte';
	import PlacePicker from '#lib/components/PlacePicker.svelte';
	import CropDialog from '#lib/components/CropDialog.svelte';
	import { uploadImage } from '#lib/upload.ts';
	import { tick } from 'svelte';
	let { data, form } = $props();
	const me = $derived(data.me!);
	const initial = $derived((me.name || me.email || '?').trim().charAt(0).toUpperCase());
	// Photo and banner are changed right where they are shown: pick, crop, upload, save.
	// svelte-ignore state_referenced_locally
	let avatarId = $state(me.avatarMediaId ?? '');
	// svelte-ignore state_referenced_locally
	let bannerId = $state(me.bannerMediaId ?? '');
	// svelte-ignore state_referenced_locally
	let avatarUrl = $state(data.avatar);
	// svelte-ignore state_referenced_locally
	let bannerUrl = $state(data.banner);
	let crop = $state<{ file: File; which: 'avatar' | 'banner' } | null>(null);
	let imgMsg = $state('');
	let busy = $state(false);
	let formEl = $state<HTMLFormElement>();
	const choose = (which: 'avatar' | 'banner') => (e: Event & { currentTarget: HTMLInputElement }) => {
		const f = e.currentTarget.files?.[0];
		e.currentTarget.value = '';
		if (!f) return;
		if (!/^image\/(jpeg|png|webp)$/.test(f.type)) { toast.error('Pilih gambar JPG, PNG atau WebP.'); return; }
		imgMsg = '';
		crop = { file: f, which };
	};
	async function cropped(blob: Blob) {
		const which = crop!.which;
		crop = null;
		busy = true;
		imgMsg = 'Mengunggah…';
		try {
			const id = await uploadImage(blob);
			const local = URL.createObjectURL(blob);
			if (which === 'avatar') { avatarId = id; avatarUrl = local; } else { bannerId = id; bannerUrl = local; }
			await tick();
			imgMsg = '';
			formEl?.requestSubmit();
		} catch (e) {
			imgMsg = '';
			toast.error((e as Error).message);
		} finally {
			busy = false;
		}
	}
	const genders = [{ value: 'male', label: 'Laki-laki' }, { value: 'female', label: 'Perempuan' }, { value: 'undisclosed', label: 'Tidak ingin menyebutkan' }];
	// svelte-ignore state_referenced_locally
	let birthDate = $state(me.birthDate ?? '');
	// svelte-ignore state_referenced_locally
	let gen = $state(me.gender ?? '');
	// svelte-ignore state_referenced_locally
	let country = $state(me.country ?? '');
	// svelte-ignore state_referenced_locally
	let city = $state(me.city ?? '');
	const kind = $derived(me.roles?.some((r) => r === 'admin' || r === 'super_admin') ? 'Staf platform' : 'Pengguna');
</script>

<svelte:head><title>Profil — Golan Event</title></svelte:head>

<section class="card top">
	<div class="banner" style:background-image={bannerUrl ? `url(${bannerUrl})` : undefined}>
		<label class="chg" class:busy>
			<Icon name="upload" size={16} /><span>{bannerUrl ? 'Ganti banner' : 'Tambah banner'}</span>
			<input class="sr-only" type="file" accept="image/jpeg,image/png,image/webp" aria-label="Ganti banner" disabled={busy} onchange={choose('banner')} />
		</label>
	</div>
	<div class="who">
		<label class="av" class:busy title="Ganti foto profil">
			{#if avatarUrl}<img src={avatarUrl} alt="" />{:else}{initial}{/if}
			<span class="cam" aria-hidden="true"><Icon name="upload" size={16} /></span>
			<input class="sr-only" type="file" accept="image/jpeg,image/png,image/webp" aria-label="Ganti foto profil" disabled={busy} onchange={choose('avatar')} />
		</label>
		<div><h1>{me.name}</h1><p class="muted">{me.email} · {kind}</p></div>
	</div>
	{#if imgMsg}<p class="hint msg" role="status">{imgMsg}</p>{/if}
</section>


<div class="split">
<form method="POST" action="?/save" use:enhance={() => ({ update }) => update({ reset: false })} bind:this={formEl} class="card stack">
	<h2>Tampilan profil</h2>
	<label><span>Nama tampilan</span><input name="displayName" required minlength="2" maxlength="60" value={me.name} data-filter="name" /></label>
	<input type="hidden" name="avatarMediaId" value={avatarId} />
	<input type="hidden" name="bannerMediaId" value={bannerId} />
	<div><button class="btn primary">Simpan</button></div>
</form>

<section class="card stack">
	<h2>Data diri</h2>
	<form method="POST" action="?/data" use:enhance={() => ({ update }) => update({ reset: false })} class="stack">
		<input type="hidden" name="displayName" value={me.name} />
		<div class="field"><label for="birthDate">Tanggal lahir</label><DateTime id="birthDate" name="birthDate" mode="date" required bind:value={birthDate} placeholder="Pilih tanggal" /></div>
		<div class="field"><label for="gender">Jenis kelamin</label><Select id="gender" name="gender" required options={genders} bind:value={gen} placeholder="Pilih" /></div>
		<PlacePicker countries={data.countries} bind:country bind:city />
		<p class="hint">Dipakai untuk rekomendasi acara dan tidak ditampilkan ke orang lain.</p>
		<div><button class="btn primary">Simpan data diri</button></div>
	</form>
</section>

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

{#if crop}
	<CropDialog file={crop.file} aspect={crop.which === 'avatar' ? 1 : 4} outWidth={crop.which === 'avatar' ? 512 : 1600} round={crop.which === 'avatar'} title={crop.which === 'avatar' ? 'Atur foto profil' : 'Atur banner'} onDone={cropped} onCancel={() => (crop = null)} />
{/if}

<style>
	.acts { display: flex; flex-wrap: wrap; gap: var(--space-3); }
	.top { padding: 0; overflow: hidden; }
	.banner { position: relative; height: 160px; background: var(--color-blue, #1538d6) center / cover; }
	.chg { position: absolute; right: var(--space-3); top: var(--space-3); display: inline-flex; align-items: center; gap: var(--space-2); min-height: 40px; padding: 0 var(--space-4); border-radius: 999px; background: var(--color-surface); color: var(--color-text); border: 2px solid var(--color-text); font-size: var(--text-sm); font-weight: var(--weight-bold); cursor: pointer; }
	.chg:hover, .chg:focus-within { background: var(--kuning); color: var(--tinta); }
	.chg:focus-within, .av:focus-within { outline: 3px solid var(--color-focus); outline-offset: 2px; }
	.busy { opacity: 0.6; cursor: progress; }
	.msg { padding: 0 var(--space-4) var(--space-3); margin: 0; }
	.who { display: flex; gap: var(--space-4); align-items: flex-end; padding: 0 var(--space-4) var(--space-4); }
	.who > div { padding-bottom: var(--space-1); min-width: 0; }
	.who h1 { margin: 0; overflow-wrap: anywhere; }
	.av { position: relative; cursor: pointer; margin-top: -44px; width: 80px; height: 80px; border-radius: 50%; display: grid; place-items: center; overflow: hidden; flex: none; font: 700 2rem var(--font-display, inherit); background: var(--color-sun, #f5b700); color: #0e1330; border: 4px solid var(--color-surface); }
	.cam { position: absolute; right: 0; bottom: 0; width: 28px; height: 28px; display: grid; place-items: center; border-radius: 50%; background: var(--color-surface); color: var(--color-text); border: 2px solid var(--color-text); }
	.av:hover .cam { background: var(--kuning); }
	.av img { width: 100%; height: 100%; object-fit: cover; }
	.stack { display: grid; gap: var(--space-3); }
	label { display: grid; gap: var(--space-2); }
</style>
