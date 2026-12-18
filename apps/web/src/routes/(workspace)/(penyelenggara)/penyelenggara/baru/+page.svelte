<script lang="ts">
	import { enhance } from '$app/forms';
	import Select from '@golan/ui/Select.svelte';
	import DateTime from '@golan/ui/DateTime.svelte';
	import Upload from '#lib/components/Upload.svelte';
	import TopicPicker from '#lib/components/TopicPicker.svelte';
	import PlacePicker from '#lib/components/PlacePicker.svelte';
	let { data, form } = $props();
	/* svelte-ignore state_referenced_locally */
	let foundedOn = $state(form?.values?.foundedOn ?? '');
	/* svelte-ignore state_referenced_locally */
	let orgType = $state(form?.values?.orgType ?? '');
	/* svelte-ignore state_referenced_locally */
	let country = $state(form?.values?.country ?? '');
	/* svelte-ignore state_referenced_locally */
	let city = $state(form?.values?.city ?? '');
	// What the admin checks against the uploaded document.
	const types = [
		{ value: 'individual', label: 'Perorangan', legal: 'Nama sesuai KTP', doc: 'Foto KTP' },
		{ value: 'community', label: 'Komunitas', legal: 'Nama penanggung jawab sesuai KTP', doc: 'Foto KTP penanggung jawab' },
		{ value: 'foundation', label: 'Yayasan atau perkumpulan', legal: 'Nama sesuai akta pendirian', doc: 'Akta pendirian dan SK Kemenkumham' },
		{ value: 'cv', label: 'CV', legal: 'Nama CV sesuai akta', doc: 'Akta pendirian dan NIB' },
		{ value: 'pt', label: 'PT', legal: 'Nama PT sesuai akta', doc: 'Akta pendirian, SK Kemenkumham dan NIB' },
		{ value: 'other', label: 'Lainnya', legal: 'Nama sesuai dokumen', doc: 'Dokumen legalitas atau identitas' }
	];
	const t = $derived(types.find((x) => x.value === orgType));
</script>

<svelte:head><title>Buat organisasi — Golan Event</title></svelte:head>

<h1>Buat organisasi</h1>
<p class="muted">Organisasi baru bisa membuat acara setelah admin memeriksa data dan dokumennya. Biasanya butuh beberapa hari kerja.</p>

<form method="POST" use:enhance class="cards2">

	<section class="card">
		<h2>Tentang organisasi</h2>
		<div class="field"><label for="orgType">Jenis</label><Select id="orgType" name="orgType" required options={types} bind:value={orgType} placeholder="Pilih jenis" /></div>
		<div class="field"><label for="name">Nama yang tampil</label><input id="name" name="name" required minlength="2" maxlength="100" value={form?.values?.name ?? ''} /></div>
		<div class="field">
			<label for="slug">Alamat halaman</label>
			<input id="slug" name="slug" required data-filter="slug" maxlength="40" pattern="[a-z0-9][a-z0-9\-]{'{1,38}'}[a-z0-9]" value={form?.values?.slug ?? ''} aria-describedby="slug-hint" />
			<p class="hint" id="slug-hint">Huruf kecil, angka dan tanda hubung, misal komunitas-jazz.</p>
		</div>
		<div class="field">
			<span class="lbl" id="topics-l">Topik, pilih 1 sampai 3</span>
			<TopicPicker value={form?.topics ?? []} />
			<p class="hint">Dipakai untuk mengelompokkan organisasi Anda dan mencocokkan pengguna yang berminat.</p>
		</div>
		<div class="field"><label for="description">Deskripsi singkat</label><textarea id="description" name="description" maxlength="2000">{form?.values?.description ?? ''}</textarea></div>
	</section>

	<div class="col">
	<section class="card">
		<h2>Alamat</h2>
		<div class="cols"><PlacePicker countries={data.countries} bind:country bind:city /></div>
		<div class="field"><label for="address">Alamat lengkap</label><textarea id="address" name="address" required minlength="8" maxlength="300">{form?.values?.address ?? ''}</textarea></div>
		<div class="field narrow"><label for="postalCode">Kode pos</label><input id="postalCode" name="postalCode" inputmode="numeric" data-filter="digits" maxlength="12" value={form?.values?.postalCode ?? ''} /></div>
	</section>

	<section class="card">
		<h2>Kontak</h2>
		<div class="cols">
			<div class="field"><label for="contactEmail">Email organisasi</label><input id="contactEmail" name="contactEmail" type="email" required maxlength="120" value={form?.values?.contactEmail ?? ''} /></div>
			<div class="field"><label for="contactPhone">Nomor telepon atau WhatsApp</label><input id="contactPhone" name="contactPhone" type="tel" required inputmode="tel" data-filter="phone" maxlength="16" value={form?.values?.contactPhone ?? ''} /></div>
		</div>
		<div class="field"><label for="foundedOn">Tanggal berdiri (boleh dikosongkan)</label><DateTime id="foundedOn" name="foundedOn" mode="date" bind:value={foundedOn} placeholder="Pilih tanggal" /></div>
		<div class="field"><label for="picName">Penanggung jawab</label><input id="picName" name="picName" required minlength="2" maxlength="80" data-filter="name" value={form?.values?.picName ?? ''} /></div>
	</section>
	</div>

	<section class="card span">
		<h2>Verifikasi</h2>
		{#if t}
			<div class="field"><label for="legalName">{t.legal}</label><input id="legalName" name="legalName" required minlength="2" maxlength="150" value={form?.values?.legalName ?? ''} /></div>
			<Upload name="documentMediaId" label={t.doc} purpose="dokumen" />
			<p class="hint">Dokumen disimpan privat dan hanya dibuka oleh admin yang memverifikasi.</p>
		{:else}
			<p class="muted">Pilih jenis organisasi dulu untuk melihat dokumen yang dibutuhkan.</p>
		{/if}
	</section>

	<div class="row span"><button class="btn primary" disabled={!t}>Ajukan organisasi</button><a class="btn soft" href="/penyelenggara">Batal</a></div>
</form>

<style>
	.cols { display: grid; gap: var(--space-3); grid-template-columns: repeat(auto-fit, minmax(220px, 1fr)); }
	.narrow { max-width: 220px; }
	.row { display: flex; gap: var(--space-3); align-items: center; }
</style>
