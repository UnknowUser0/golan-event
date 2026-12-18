<script lang="ts">
	import { enhance } from '$app/forms';
	import Upload from '#lib/components/Upload.svelte';
	import { formatRupiah, formatShort } from '@golan/ui/format';
	let { data, form } = $props();
	const owner = $derived(data.role === 'ROLE_OWNER');
	const kyc: Record<string, [string, string]> = {
		KYC_STATUS_NOT_SUBMITTED: ['Belum diajukan', 'urgent'],
		KYC_STATUS_PENDING: ['Sedang ditinjau', ''],
		KYC_STATUS_APPROVED: ['Terverifikasi', 'good'],
		KYC_STATUS_REJECTED: ['Ditolak, ajukan ulang', 'urgent']
	};
	const roleName: Record<string, string> = { ROLE_OWNER: 'Pemilik', ROLE_STAFF_CHECKIN: 'Staf check-in', ROLE_FINANCE: 'Keuangan' };
	const statusName: Record<string, string> = { EVENT_STATUS_DRAFT: 'Draf', EVENT_STATUS_PUBLISHED: 'Tayang', EVENT_STATUS_CANCELLED: 'Dibatalkan' };
	const k = $derived(kyc[data.org.kycStatus] ?? ['', '']);
</script>

<svelte:head><title>{data.org.name} — Penyelenggara</title></svelte:head>

<div class="row head">
	<h1>{data.org.name}</h1>
	<span class="badge {k[1]}">KYC: {k[0]}</span>
</div>
{#if form?.error}<p class="alert error" role="alert">{form.error}</p>{/if}
{#if form?.ok}<p class="alert ok" role="status">Tersimpan.</p>{/if}

<section class="card stack">
	<div class="row spread">
		<h2>Acara</h2>
		{#if owner}<a class="btn" href="/penyelenggara/{data.org.id}/acara/baru">Buat acara</a>{/if}
	</div>
	{#if data.events.length}
		<table>
			<thead><tr><th>Judul</th><th>Tanggal</th><th>Status</th></tr></thead>
			<tbody>
				{#each data.events as ev (ev.id)}
					<tr>
						<td><a href="/penyelenggara/{data.org.id}/acara/{ev.id}">{ev.title}</a></td>
						<td>{formatShort(ev.startsAt, ev.timezone)}</td>
						<td>{statusName[ev.status]}</td>
					</tr>
				{/each}
			</tbody>
		</table>
	{:else}
		<p class="muted">Belum ada acara.</p>
	{/if}
</section>

{#if owner && data.org.kycStatus !== 'KYC_STATUS_APPROVED' && data.org.kycStatus !== 'KYC_STATUS_PENDING'}
	<section class="card">
		<h2>Verifikasi (KYC)</h2>
		<p class="muted">Wajib sebelum menjual tiket berbayar. Acara gratis bisa tayang tanpa verifikasi.</p>
		<form method="POST" action="?/submitKyc" use:enhance>
			<div class="field"><label for="legalName">Nama sesuai dokumen</label><input id="legalName" name="legalName" required /></div>
			<Upload name="documentMediaId" label="KTP atau akta badan usaha" purpose="dokumen" />
			<button class="btn">Ajukan verifikasi</button>
		</form>
	</section>
{/if}

{#if data.balance}
	<section class="card">
		<h2>Saldo</h2>
		<div class="money">
			<div><p class="muted">Tertahan sampai acara selesai</p><strong>{formatRupiah(data.balance.pending?.idr ?? 0)}</strong></div>
			<div><p class="muted">Siap dicairkan</p><strong>{formatRupiah(data.balance.available?.idr ?? 0)}</strong></div>
			<div><p class="muted">Sudah dicairkan</p><strong>{formatRupiah(data.balance.paidOut?.idr ?? 0)}</strong></div>
		</div>
		<p class="hint">Sudah dipotong biaya platform. Pembeli tidak dikenai biaya tambahan.</p>
		<a class="btn soft" href="/penyelenggara/{data.org.id}/keuangan">Tarik dana &amp; riwayat penarikan</a>
	</section>
{/if}

{#if data.role === 'ROLE_OWNER' || data.role === 'ROLE_FINANCE'}
	<section class="card">
		<h2>Rekening pencairan</h2>
		{#if data.payout}
			<p>{data.payout.bankCode.toUpperCase()} ···· {data.payout.accountNumberLast4} a.n. {data.payout.accountHolder}</p>
		{:else}
			<p class="muted">Belum diatur.</p>
		{/if}
		{#if owner && data.org.kycStatus === 'KYC_STATUS_APPROVED'}
			<form method="POST" action="?/payout" use:enhance class="cols">
				<div class="field"><label for="bankCode">Kode bank</label><input id="bankCode" name="bankCode" required data-filter="bank" maxlength="16" placeholder="bca" /></div>
				<div class="field"><label for="accountNumber">Nomor rekening</label><input id="accountNumber" name="accountNumber" required inputmode="numeric" data-filter="digits" maxlength="20" autocomplete="off" /></div>
				<div class="field"><label for="accountHolder">Nama pemilik</label><input id="accountHolder" name="accountHolder" required data-filter="name" maxlength="80" /></div>
				<button class="btn">Simpan rekening</button>
			</form>
		{/if}
	</section>
{/if}

<section class="card">
	<h2>Tim</h2>
	<table>
		<thead><tr><th>Nama</th><th>Peran</th><th><span class="sr-only">Aksi</span></th></tr></thead>
		<tbody>
			{#each data.members as m (m.userId)}
				<tr>
					<td>{m.name || m.email}<br /><span class="muted">{m.email}</span></td>
					<td>{roleName[m.role]}</td>
					<td>
						{#if owner}
							<form method="POST" action="?/removeMember" use:enhance>
								<input type="hidden" name="userId" value={m.userId} />
								<button class="btn danger" aria-label="Keluarkan {m.name || m.email}">Keluarkan</button>
							</form>
						{/if}
					</td>
				</tr>
			{/each}
		</tbody>
	</table>
	{#if owner}
		<form method="POST" action="?/addMember" use:enhance class="cols">
			<div class="field"><label for="email">Email (sudah pernah masuk)</label><input id="email" name="email" type="email" required maxlength="254" /></div>
			<div class="field">
				<label for="role">Peran</label>
				<select id="role" name="role">
					<option value="ROLE_STAFF_CHECKIN">Staf check-in</option>
					<option value="ROLE_FINANCE">Keuangan</option>
					<option value="ROLE_OWNER">Pemilik</option>
				</select>
			</div>
			<button class="btn soft">Tambah anggota</button>
		</form>
	{/if}
</section>

<style>
	.money { display: grid; gap: var(--space-3); grid-template-columns: repeat(auto-fit, minmax(160px, 1fr)); }
	.money p { margin: 0; font-size: var(--text-xs); }
	.money strong { font-size: var(--text-lg); }
	.head { justify-content: space-between; }
	.spread { justify-content: space-between; }
	section { margin-top: var(--space-4); }
	.cols { display: grid; gap: var(--space-3); grid-template-columns: repeat(auto-fit, minmax(200px, 1fr)); align-items: end; margin-top: var(--space-4); }
	.cols .field { margin: 0; }
	td form { margin: 0; }
</style>
