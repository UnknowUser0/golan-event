<script lang="ts">
	import { enhance } from '$app/forms';
	import { batchLabel } from '#lib/admin.ts';
	import { formatRupiah, formatShort } from '@golan/ui/format';
	let { data, form } = $props();
	const tzLabel = (z: string) => data.timezones.find(([v]) => v === z)?.[1] ?? z;
	const name = (id: string) => data.names[id] ?? id.slice(0, 8);
</script>

<svelte:head><title>Pencairan — Admin Golan Event</title></svelte:head>

<h1>Pencairan dana penyelenggara</h1>
<p class="muted">
	Dana tiket tertahan sampai acara selesai ditambah masa tahan, lalu bisa ditarik kapan saja dan ditransfer pada tanggal cair.
	Pengajuan ke Midtrans dan persetujuannya harus oleh dua admin berbeda.
</p>
{#if form?.error}<p class="alert error" role="alert">{form.error}</p>{:else if form?.ok}<p class="alert ok" role="status">Tersimpan.</p>{/if}

{#snippet policyForm(p: typeof data.def, orgId: string)}
	<form method="POST" action="?/setPolicy" use:enhance class="policy">
		{#if orgId}<input type="hidden" name="organizationId" value={orgId} />{/if}
		<div><label for="day-{orgId}">Tanggal cair</label><input id="day-{orgId}" name="day" type="number" min="1" max="28" required value={p?.payoutDayOfMonth ?? 5} /></div>
		<div><label for="cut-{orgId}">Batas pengajuan</label><input id="cut-{orgId}" name="cutoff" type="time" required value={p?.cutoffTime ?? '10:00'} /></div>
		<div>
			<label for="tz-{orgId}">Zona waktu</label>
			<select id="tz-{orgId}" name="timezone">
				{#each data.timezones as [v, l] (v)}<option value={v} selected={v === (p?.timezone ?? 'Asia/Jakarta')}>{l}</option>{/each}
			</select>
		</div>
		<div><label for="hold-{orgId}">Masa tahan (hari)</label><input id="hold-{orgId}" name="holdDays" type="number" min="0" max="365" required value={p?.holdDaysAfterEvent ?? 7} /></div>
		<div><label for="min-{orgId}">Minimal penarikan (Rp)</label><input id="min-{orgId}" name="minWithdrawal" inputmode="numeric" data-filter="money" maxlength="10" required value={p?.minWithdrawalAmount?.idr ?? '50000'} /></div>
		<div class="check"><label><input type="checkbox" name="shift" checked={p?.shiftToNextBusinessDay ?? true} /> Geser ke hari kerja berikutnya</label></div>
		<button class="btn">Simpan</button>
	</form>
{/snippet}

<section class="card">
	<h2>Aturan bawaan</h2>
	<p class="hint">Berlaku untuk semua penyelenggara tanpa aturan khusus. Libur nasional belum dihitung, hanya Sabtu dan Minggu.</p>
	{@render policyForm(data.def, '')}
</section>

<section class="card">
	<h2>Aturan khusus per penyelenggara ({data.overrides.length})</h2>
	{#each data.overrides as o (o.organizationId)}
		<details>
			<summary>
				<strong>{name(o.organizationId!)}</strong> · tanggal {o.payoutDayOfMonth}, batas {o.cutoffTime} {tzLabel(o.timezone)}, tahan {o.holdDaysAfterEvent} hari
			</summary>
			{@render policyForm(o, o.organizationId!)}
			<form method="POST" action="?/deletePolicy" use:enhance>
				<input type="hidden" name="organizationId" value={o.organizationId} />
				<button class="btn ghost">Kembalikan ke aturan bawaan</button>
			</form>
		</details>
	{:else}
		<p class="muted">Belum ada.</p>
	{/each}
	<details>
		<summary>Tambah aturan khusus</summary>
		<form method="POST" action="?/setPolicy" use:enhance class="policy">
			<div class="wide"><label for="new-org">ID organisasi</label><input id="new-org" name="organizationId" required data-filter="id" maxlength="64" /></div>
			<div><label for="new-day">Tanggal cair</label><input id="new-day" name="day" type="number" min="1" max="28" required value="5" /></div>
			<div><label for="new-cut">Batas pengajuan</label><input id="new-cut" name="cutoff" type="time" required value="10:00" /></div>
			<input type="hidden" name="timezone" value="Asia/Jakarta" />
			<div><label for="new-hold">Masa tahan (hari)</label><input id="new-hold" name="holdDays" type="number" min="0" max="365" required value="7" /></div>
			<div><label for="new-min">Minimal penarikan (Rp)</label><input id="new-min" name="minWithdrawal" inputmode="numeric" data-filter="money" maxlength="10" required value="50000" /></div>
			<div class="check"><label><input type="checkbox" name="shift" checked /> Geser ke hari kerja berikutnya</label></div>
			<button class="btn">Tambah</button>
		</form>
	</details>
</section>

<section class="card">
	<h2>Batch pencairan</h2>
	<form method="GET" class="row">
		<label class="sr-only" for="status">Status</label>
		<select id="status" name="status">
			<option value="">Semua status</option>
			{#each data.statuses as s (s)}<option value={s} selected={s === data.status}>{batchLabel[s]}</option>{/each}
		</select>
		<button class="btn soft">Tampilkan</button>
	</form>
	<div class="scroll">
		<table>
			<thead><tr><th>Penyelenggara</th><th>Periode</th><th>Jumlah</th><th>Rekening</th><th>Status</th><th>Tindakan</th></tr></thead>
			<tbody>
				{#each data.batches as b (b.id)}
					<tr>
						<td>{name(b.organizationId)}<br /><span class="hint">{b.withdrawals ?? 0} penarikan · {formatShort(b.createdAt)}</span></td>
						<td>{b.period}</td>
						<td>{formatRupiah(b.amount?.idr)}</td>
						<td>{b.bankCode?.toUpperCase()} ···{b.accountLast4}</td>
						<td>
							<span class="badge" class:good={b.status === 'BATCH_STATUS_COMPLETED'} class:urgent={['BATCH_STATUS_FAILED', 'BATCH_STATUS_SUBMIT_UNKNOWN', 'BATCH_STATUS_REJECTED'].includes(b.status)}>{batchLabel[b.status] ?? b.status}</span>
							{#if b.referenceNo}<br /><span class="hint">Ref {b.referenceNo}</span>{/if}
							{#if b.error}<br /><span class="hint">{b.error}</span>{/if}
						</td>
						<td class="actions">
							{#if b.status === 'BATCH_STATUS_PENDING_SUBMIT'}
								<form method="POST" action="?/submit" use:enhance={({ cancel }) => { if (!confirm(`Ajukan ${formatRupiah(b.amount?.idr)} ke Midtrans?`)) cancel(); }}>
									<input type="hidden" name="id" value={b.id} /><button class="btn">Ajukan ke Midtrans</button>
								</form>
							{:else if b.status === 'BATCH_STATUS_AWAITING_APPROVAL'}
								{#if b.makerId === data.meId}
									<p class="hint">Anda yang mengajukan. Persetujuan harus oleh admin lain.</p>
								{:else}
									<form method="POST" action="?/approve" use:enhance={({ cancel }) => { if (!confirm(`Setujui transfer ${formatRupiah(b.amount?.idr)}? Uang akan dikirim.`)) cancel(); }} class="row">
										<input type="hidden" name="id" value={b.id} />
										<label class="sr-only" for="otp-{b.id}">OTP</label>
										<input id="otp-{b.id}" name="otp" inputmode="numeric" data-filter="digits" maxlength="8" autocomplete="one-time-code" placeholder="OTP (jika diminta)" />
										<button class="btn">Setujui</button>
									</form>
								{/if}
							{:else if b.status === 'BATCH_STATUS_SUBMIT_UNKNOWN'}
								<form method="POST" action="?/resolve" use:enhance class="row">
									<input type="hidden" name="id" value={b.id} />
									<label class="sr-only" for="ref-{b.id}">Nomor referensi</label>
									<input id="ref-{b.id}" name="referenceNo" data-filter="id" maxlength="64" placeholder="Ref dari portal Midtrans (kosongkan jika tidak ada)" />
									<button class="btn soft">Selesaikan</button>
								</form>
							{/if}
							{#if b.status === 'BATCH_STATUS_PENDING_SUBMIT' || b.status === 'BATCH_STATUS_AWAITING_APPROVAL'}
								<form method="POST" action="?/reject" use:enhance class="row">
									<input type="hidden" name="id" value={b.id} />
									<label class="sr-only" for="why-{b.id}">Alasan</label>
									<input id="why-{b.id}" name="reason" maxlength="200" required placeholder="Alasan menolak" />
									<button class="btn danger">Tolak</button>
								</form>
							{/if}
						</td>
					</tr>
				{:else}
					<tr><td colspan="6" class="muted">Tidak ada batch.</td></tr>
				{/each}
			</tbody>
		</table>
	</div>
	{#if data.next}
		<a class="btn ghost" href="?{new URLSearchParams({ status: data.status, page: data.next })}">Berikutnya</a>
	{/if}
</section>

<style>
	section { margin-top: var(--space-4); }
	.policy { display: grid; gap: var(--space-3); grid-template-columns: repeat(auto-fill, minmax(170px, 1fr)); align-items: end; margin-top: var(--space-3); }
	.policy .wide { grid-column: 1 / -1; }
	.check label { display: flex; gap: var(--space-2); align-items: center; font-weight: normal; }
	.check input { width: auto; min-height: 0; }
	details { border-top: 1px solid var(--color-border); padding-block: var(--space-3); }
	summary { cursor: pointer; }
	.scroll { overflow-x: auto; }
	.actions form + form { margin-top: var(--space-2); }
	.actions input { min-width: 180px; }
</style>
