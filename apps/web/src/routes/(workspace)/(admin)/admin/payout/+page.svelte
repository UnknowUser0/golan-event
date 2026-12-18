<script lang="ts">
	import Pager from '@golan/ui/Pager.svelte';
	import { confirmDialog } from '@golan/ui/confirm';
	import NumberField from '@golan/ui/NumberField.svelte';
	import DateTime from '@golan/ui/DateTime.svelte';
	import Select from '@golan/ui/Select.svelte';
	import Check from '@golan/ui/Check.svelte';
	import Disclosure from '@golan/ui/Disclosure.svelte';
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
		<div><label for="day-{orgId}">Tanggal cair</label><NumberField id="day-{orgId}" name="day" min={1} max={28} required value={String(p?.payoutDayOfMonth ?? 5)} /></div>
		<div><label for="cut-{orgId}">Batas pengajuan</label><DateTime id="cut-{orgId}" name="cutoff" mode="time" required value={p?.cutoffTime ?? '10:00'} /></div>
		<div>
			<label for="tz-{orgId}">Zona waktu</label>
			<Select id="tz-{orgId}" name="timezone" value={p?.timezone ?? 'Asia/Jakarta'} options={data.timezones.map(([v, l]) => ({ value: v, label: l }))} />
		</div>
		<div><label for="hold-{orgId}">Masa tahan (hari)</label><NumberField id="hold-{orgId}" name="holdDays" min={0} max={365} required value={String(p?.holdDaysAfterEvent ?? 7)} /></div>
		<div><label for="min-{orgId}">Minimal penarikan (Rp)</label><input id="min-{orgId}" name="minWithdrawal" inputmode="numeric" data-filter="money" maxlength="10" required value={p?.minWithdrawalAmount?.idr ?? '50000'} /></div>
		<div class="check"><Check name="shift" checked={p?.shiftToNextBusinessDay ?? true}>Geser ke hari kerja berikutnya</Check></div>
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
		<Disclosure>
			{#snippet title()}<strong>{name(o.organizationId!)}</strong> · tanggal {o.payoutDayOfMonth}, batas {o.cutoffTime} {tzLabel(o.timezone)}, tahan {o.holdDaysAfterEvent} hari{/snippet}
			{@render policyForm(o, o.organizationId!)}
			<form method="POST" action="?/deletePolicy" use:enhance>
				<input type="hidden" name="organizationId" value={o.organizationId} />
				<button class="btn ghost">Kembalikan ke aturan bawaan</button>
			</form>
		</Disclosure>
	{:else}
		<p class="muted">Belum ada.</p>
	{/each}
	<Disclosure title="Tambah aturan khusus">
		<form method="POST" action="?/setPolicy" use:enhance class="policy">
			<div class="wide"><label for="new-org">ID organisasi</label><input id="new-org" name="organizationId" required data-filter="id" maxlength="64" /></div>
			<div><label for="new-day">Tanggal cair</label><NumberField id="new-day" name="day" min={1} max={28} required value="5" /></div>
			<div><label for="new-cut">Batas pengajuan</label><DateTime id="new-cut" name="cutoff" mode="time" required value="10:00" /></div>
			<input type="hidden" name="timezone" value="Asia/Jakarta" />
			<div><label for="new-hold">Masa tahan (hari)</label><NumberField id="new-hold" name="holdDays" min={0} max={365} required value="7" /></div>
			<div><label for="new-min">Minimal penarikan (Rp)</label><input id="new-min" name="minWithdrawal" inputmode="numeric" data-filter="money" maxlength="10" required value="50000" /></div>
			<div class="check"><Check name="shift" checked>Geser ke hari kerja berikutnya</Check></div>
			<button class="btn">Tambah</button>
		</form>
	</Disclosure>
</section>

<section class="card">
	<h2>Batch pencairan</h2>
	<form method="GET" class="row">
		<label class="sr-only" for="status">Status</label>
		<Select id="status" name="status" label="Status" value={data.status ?? ''} options={[{ value: '', label: 'Semua status' }, ...data.statuses.map((s) => ({ value: s, label: batchLabel[s] }))]} />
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
								<form method="POST" action="?/submit" use:enhance={async ({ cancel }) => { if (!(await confirmDialog(`Ajukan ${formatRupiah(b.amount?.idr)} ke Midtrans?`))) cancel(); }}>
									<input type="hidden" name="id" value={b.id} /><button class="btn">Ajukan ke Midtrans</button>
								</form>
							{:else if b.status === 'BATCH_STATUS_AWAITING_APPROVAL'}
								{#if b.makerId === data.meId}
									<p class="hint">Anda yang mengajukan. Persetujuan harus oleh admin lain.</p>
								{:else}
									<form method="POST" action="?/approve" use:enhance={async ({ cancel }) => { if (!(await confirmDialog(`Setujui transfer ${formatRupiah(b.amount?.idr)}? Uang akan dikirim.`))) cancel(); }} class="row">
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
	<Pager next={data.next} nextHref={(t) => `?${new URLSearchParams({ status: data.status, page: t })}`} firstHref={data.page ? `?${new URLSearchParams({ status: data.status })}` : undefined} label="Halaman pencairan" />
</section>

<style>
	.policy { display: flex; flex-wrap: wrap; gap: var(--space-3); align-items: end; margin-top: var(--space-3); }
	/* Fields grow to fill each row, so a short last row never leaves a hole. */
	.policy > :global(*) { flex: 1 1 170px; }
	.policy .wide { flex-basis: 100%; }
	.check label { display: flex; gap: var(--space-2); align-items: center; font-weight: normal; }
	.check input { width: auto; min-height: 0; }
	:global(.ds) { border-top: 1px solid var(--color-border); padding-block: var(--space-2); }
	.scroll { overflow-x: auto; }
	.actions form + form { margin-top: var(--space-2); }
	.actions input { min-width: 180px; }
</style>
