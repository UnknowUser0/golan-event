<script lang="ts">
	import Select from '@golan/ui/Select.svelte';
	import DateTime from '@golan/ui/DateTime.svelte';
	import { BANKS, accountMax, accountHint, accountError, groupAccount } from '#lib/banks.ts';
	let bank = $state('');
	let digits = $state('');
	let accErr = $state('');
	// Keep only digits, cut to the bank's length, and let groupAccount redraw the spaces.
	const onAcc = (e: Event & { currentTarget: HTMLInputElement }) => {
		digits = e.currentTarget.value.replace(/\D/g, '').slice(0, accountMax(bank));
		e.currentTarget.value = groupAccount(digits);
		accErr = '';
	};
	$effect(() => { digits = digits.slice(0, accountMax(bank)); });
	import { enhance } from '$app/forms';
	import Icon from '@golan/ui/Icon.svelte';
	import TopicPicker from '#lib/components/TopicPicker.svelte';
	import Upload from '#lib/components/Upload.svelte';
	let { data, form } = $props();
	const b = $derived(data.orgBase);
	const approved = $derived(b.org.kycStatus === 'KYC_STATUS_APPROVED');
	const canApply = $derived(!approved && b.org.kycStatus !== 'KYC_STATUS_PENDING');
	const kyc: Record<string, [string, string]> = {
		KYC_STATUS_NOT_SUBMITTED: ['Belum diajukan', 'urgent'],
		KYC_STATUS_PENDING: ['Menunggu verifikasi', ''],
		KYC_STATUS_APPROVED: ['Terverifikasi', 'good'],
		KYC_STATUS_REJECTED: ['Ditolak', 'urgent']
	};
	const status = $derived(kyc[b.org.kycStatus] ?? ['', '']);
	const sections = [['profil', 'Profil publik', 'user'], ['verifikasi', 'Data verifikasi', 'shield'], ['rekening', 'Rekening pencairan', 'wallet']] as const;
</script>

<svelte:head><title>Pengaturan — {b.org.name}</title></svelte:head>

<h1>Pengaturan</h1>

<div class="layout">
	<nav class="jump" aria-label="Bagian pengaturan">
		{#each sections as [id, label, icon] (id)}<a href="#{id}"><Icon name={icon} size={18} />{label}</a>{/each}
	</nav>

	<div class="stack">
		<section id="profil" class="card" aria-labelledby="h-profil">
			<header class="sh"><h2 id="h-profil">Profil publik</h2><p class="muted">Yang dilihat pembeli di halaman organisasi dan kartu acara.</p></header>
			<form method="POST" action="?/save" use:enhance class="form">
				<div class="media">
					<Upload name="bannerMediaId" label="Banner" aspect={4} outWidth={1600} value={b.org.bannerMediaId ?? ''} preview={b.banner} />
					<Upload name="logoMediaId" label="Foto profil atau logo" aspect={1} outWidth={512} value={b.org.logoMediaId} preview={b.logo} />
				</div>
				<div class="field"><label for="name">Nama yang tampil</label><input id="name" name="name" required minlength="2" maxlength="100" value={b.org.name} /></div>
				<div class="field"><span class="lbl">Topik, pilih 1 sampai 3</span><TopicPicker value={b.org.topics ?? []} /></div>
				<div class="field"><label for="foundedOn">Tanggal berdiri</label><DateTime id="foundedOn" name="foundedOn" mode="date" value={b.org.foundedOn ?? ''} placeholder="Pilih tanggal" /></div>
				<div class="field"><label for="description">Deskripsi</label><textarea id="description" name="description" maxlength="2000">{b.org.description}</textarea></div>
				<div class="row"><button class="btn">Simpan profil</button></div>
			</form>
		</section>

		<section id="verifikasi" class="card" aria-labelledby="h-verifikasi">
			<header class="sh">
				<h2 id="h-verifikasi">Data verifikasi</h2>
				{#if status[0]}<span class="badge {status[1]}">{status[0]}</span>{/if}
			</header>
			<dl class="facts">
				<dt>Alamat</dt><dd>{b.org.address}, {b.org.city}, {b.org.country} {b.org.postalCode}</dd>
				<dt>Kontak</dt><dd>{b.org.contactEmail} · {b.org.contactPhone}</dd>
				<dt>Penanggung jawab</dt><dd>{b.org.picName}</dd>
			</dl>
			<p class="hint">Untuk mengubah data ini, hubungi admin.</p>
			{#if canApply}
				<form method="POST" action="?/submitKyc" use:enhance class="form sub">
					<h3>Ajukan verifikasi ulang</h3>
					<p class="muted">Pengajuan sebelumnya ditolak atau belum ada. Unggah dokumen yang jelas dan terbaca.</p>
					<div class="field"><label for="legalName">Nama sesuai dokumen</label><input id="legalName" name="legalName" required /></div>
					<Upload name="documentMediaId" label="KTP atau akta badan usaha" purpose="dokumen" />
					<div class="row"><button class="btn">Ajukan verifikasi</button></div>
				</form>
			{/if}
		</section>

		<section id="rekening" class="card" aria-labelledby="h-rekening">
			<header class="sh"><h2 id="h-rekening">Rekening pencairan</h2><p class="muted">Tujuan transfer saat saldo ditarik.</p></header>
			{#if data.payout}
				<div class="acct"><Icon name="wallet" size={22} /><span><strong>{data.payout.bankCode.toUpperCase()} ···· {data.payout.accountNumberLast4}</strong><small>a.n. {data.payout.accountHolder}</small></span></div>
			{:else}
				<p class="muted">Belum diatur.</p>
			{/if}
			{#if approved}
				<form method="POST" action="?/payout" use:enhance={({ cancel }) => { accErr = accountError(bank, digits); if (accErr) cancel(); }} class="form sub">
					<h3>{data.payout ? 'Ganti rekening' : 'Atur rekening'}</h3>
					<div class="cols">
						<div class="field"><label for="bankCode">Bank</label><Select id="bankCode" name="bankCode" options={BANKS} bind:value={bank} required placeholder="Pilih bank" /></div>
						<div class="field">
							<label for="accountNumber">Nomor rekening</label>
							<input id="accountNumber" required inputmode="numeric" autocomplete="off" maxlength={accountMax(bank) + 6} aria-describedby="acc-hint" value={groupAccount(digits)} oninput={onAcc} />
							<input type="hidden" name="accountNumber" value={digits} />
							<p class="hint" id="acc-hint">{bank ? accountHint(bank) : 'Pilih bank untuk melihat panjang nomor.'}</p>
						</div>
						<div class="field"><label for="accountHolder">Nama pemilik</label><input id="accountHolder" name="accountHolder" required data-filter="name" maxlength="80" /></div>
					</div>
					{#if accErr}<p class="field-error" role="alert">{accErr}</p>{/if}
					<div class="row"><button class="btn">Simpan rekening</button></div>
				</form>
			{:else}
				<p class="hint">Rekening bisa diatur setelah organisasi diverifikasi.</p>
			{/if}
		</section>
	</div>
</div>

<style>
	.layout { display: grid; gap: var(--space-6); align-items: start; }
	@media (min-width: 960px) { .layout { grid-template-columns: 220px minmax(0, 1fr); } .jump { position: sticky; top: 84px; } }
	.jump { display: flex; flex-wrap: wrap; gap: var(--space-2); }
	@media (min-width: 960px) { .jump { display: grid; gap: var(--space-1); } }
	.jump a { display: flex; align-items: center; gap: var(--space-3); min-height: 44px; padding: 0 var(--space-3); border-radius: 14px; color: var(--color-text); text-decoration: none; font-weight: var(--weight-bold); font-size: var(--text-sm); border: 1.5px solid var(--color-border); background: var(--color-surface); }
	.jump a:hover { background: var(--color-primary-soft); }
	@media (min-width: 960px) { .jump a { border-color: transparent; background: none; } }
	.stack { display: grid; gap: var(--space-6); min-width: 0; }
	section { scroll-margin-top: 84px; display: grid; gap: var(--space-4); }
	.sh { display: flex; flex-wrap: wrap; align-items: baseline; justify-content: space-between; gap: var(--space-1) var(--space-4); }
	.sh h2, h3 { margin: 0; }
	.sh p { margin: 0; flex-basis: 100%; }
	.form { display: grid; gap: var(--space-4); }
	.form .field { margin: 0; }
	.form.sub { border-top: 1.5px dashed var(--color-border); padding-top: var(--space-4); }
	.media { display: grid; gap: var(--space-4); grid-template-columns: repeat(auto-fit, minmax(240px, 1fr)); }
	.facts { display: grid; grid-template-columns: max-content 1fr; gap: var(--space-2) var(--space-4); margin: 0; }
	.facts dt { color: var(--color-text-muted); }
	.facts dd { margin: 0; overflow-wrap: anywhere; }
	.hint { margin: 0; }
	.acct { display: flex; align-items: center; gap: var(--space-3); padding: var(--space-4); border-radius: 18px; background: var(--color-primary-soft); color: var(--color-on-primary-soft); }
	.acct span { display: grid; }
	.cols { display: grid; gap: var(--space-3); grid-template-columns: repeat(auto-fit, minmax(200px, 1fr)); }
</style>
