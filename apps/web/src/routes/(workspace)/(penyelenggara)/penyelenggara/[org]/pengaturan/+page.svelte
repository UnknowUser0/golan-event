<script lang="ts">
	import { enhance } from '$app/forms';
	import TopicPicker from '#lib/components/TopicPicker.svelte';
	import Upload from '#lib/components/Upload.svelte';
	let { data, form } = $props();
	const b = $derived(data.orgBase);
	const approved = $derived(b.org.kycStatus === 'KYC_STATUS_APPROVED');
	const canApply = $derived(!approved && b.org.kycStatus !== 'KYC_STATUS_PENDING');
</script>

<svelte:head><title>Pengaturan — {b.org.name}</title></svelte:head>

<h1>Pengaturan</h1>
{#if form?.error}<p class="alert error" role="alert">{form.error}</p>{/if}
{#if form?.ok}<p class="alert ok" role="status">Tersimpan.</p>{/if}

<div class="split">
<section class="card">
	<h2>Profil organisasi</h2>
	<form method="POST" action="?/save" use:enhance>
		<Upload name="bannerMediaId" label="Banner (disarankan 1600×400)" value={b.org.bannerMediaId ?? ''} preview={b.banner} />
		<Upload name="logoMediaId" label="Foto profil atau logo" value={b.org.logoMediaId} preview={b.logo} />
		<div class="field"><label for="name">Nama yang tampil</label><input id="name" name="name" required minlength="2" maxlength="100" value={b.org.name} /></div>
		<div class="field"><span class="lbl">Topik, pilih 1 sampai 3</span><TopicPicker value={b.org.topics ?? []} /></div>
		<div class="field"><label for="description">Deskripsi</label><textarea id="description" name="description" maxlength="2000">{b.org.description}</textarea></div>
		<button class="btn">Simpan profil</button>
	</form>
</section>

<div class="col">
<section class="card">
	<h2>Data verifikasi</h2>
	<dl class="facts">
		<dt>Alamat</dt><dd>{b.org.address}, {b.org.city}, {b.org.country} {b.org.postalCode}</dd>
		<dt>Kontak</dt><dd>{b.org.contactEmail} · {b.org.contactPhone}</dd>
		<dt>Penanggung jawab</dt><dd>{b.org.picName}</dd>
	</dl>
	<p class="hint">Untuk mengubah data ini, hubungi admin.</p>
	{#if canApply}
		<h3>Ajukan verifikasi ulang</h3>
		<p class="muted">Pengajuan sebelumnya ditolak atau belum ada. Unggah dokumen yang jelas dan terbaca.</p>
		<form method="POST" action="?/submitKyc" use:enhance>
			<div class="field"><label for="legalName">Nama sesuai dokumen</label><input id="legalName" name="legalName" required /></div>
			<Upload name="documentMediaId" label="KTP atau akta badan usaha" purpose="dokumen" />
			<button class="btn">Ajukan verifikasi</button>
		</form>
	{/if}
</section>

<section class="card">
	<h2>Rekening pencairan</h2>
	{#if data.payout}
		<p>{data.payout.bankCode.toUpperCase()} ···· {data.payout.accountNumberLast4} a.n. {data.payout.accountHolder}</p>
	{:else}
		<p class="muted">Belum diatur.</p>
	{/if}
	{#if approved}
		<form method="POST" action="?/payout" use:enhance class="cols">
			<div class="field"><label for="bankCode">Kode bank</label><input id="bankCode" name="bankCode" required data-filter="bank" maxlength="16" placeholder="bca" /></div>
			<div class="field"><label for="accountNumber">Nomor rekening</label><input id="accountNumber" name="accountNumber" required inputmode="numeric" data-filter="digits" maxlength="20" autocomplete="off" /></div>
			<div class="field"><label for="accountHolder">Nama pemilik</label><input id="accountHolder" name="accountHolder" required data-filter="name" maxlength="80" /></div>
			<button class="btn">Simpan rekening</button>
		</form>
	{:else}
		<p class="hint">Rekening bisa diatur setelah organisasi diverifikasi.</p>
	{/if}
</section>
</div>
</div>

<style>
	h2 { margin-top: 0; }
	.facts { display: grid; grid-template-columns: max-content 1fr; gap: var(--space-2) var(--space-4); margin: 0; }
	.facts dt { color: var(--color-text-muted); }
	.facts dd { margin: 0; }
	.cols { display: grid; gap: var(--space-3); grid-template-columns: repeat(auto-fit, minmax(200px, 1fr)); align-items: end; margin-top: var(--space-4); }
	.cols .field { margin: 0; }
</style>
