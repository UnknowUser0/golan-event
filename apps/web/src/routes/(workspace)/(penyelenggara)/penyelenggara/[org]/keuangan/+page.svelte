<script lang="ts">
	import { confirmDialog } from '@golan/ui/confirm';
	import { enhance } from '$app/forms';
	import Metric from '@golan/ui/Metric.svelte';
	import { withdrawalLabel } from '#lib/admin.ts';
	import { formatDate, formatRupiah, formatShort, formatTime, rupiahShort } from '@golan/ui/format';
	let { data, form } = $props();
	const o = $derived(data.overview);
	const tz = $derived(o.policy?.timezone ?? 'Asia/Jakarta');
	const withdrawable = $derived(Number(o.withdrawable?.idr ?? 0));
	const min = $derived(Number(o.policy?.minWithdrawalAmount?.idr ?? 0));
</script>

<svelte:head><title>Keuangan — {data.org.name}</title></svelte:head>

<h1>Keuangan &amp; penarikan</h1>
{#if form?.error}<p class="alert error" role="alert">{form.error}</p>{:else if form?.ok}<p class="alert ok" role="status">Tersimpan.</p>{/if}

<div class="metrics {data.pending !== null ? 'm3' : 'm2'}">
	<Metric icon="wallet" label="Bisa ditarik sekarang" value={rupiahShort(withdrawable)} hint="{formatRupiah(withdrawable)}, setelah masa tahan acara" />
	<Metric icon="list" label="Sedang dalam penarikan" value={rupiahShort(o.reserved?.idr)} hint="{formatRupiah(o.reserved?.idr)}, menunggu tanggal cair" />
	{#if data.pending !== null}<Metric icon="calendar" label="Tertahan sampai acara selesai" value={rupiahShort(data.pending)} hint="{formatRupiah(data.pending)}, belum bisa ditarik" />{/if}
</div>

<div class="split">
<section class="card">
	<h2>Riwayat penarikan</h2>
	<table>
		<thead><tr><th>Tanggal</th><th>Jumlah</th><th>Status</th><th></th></tr></thead>
		<tbody>
			{#each o.withdrawals ?? [] as w (w.id)}
				<tr>
					<td>{formatShort(w.createdAt, tz)}</td>
					<td>{formatRupiah(w.amount?.idr)}</td>
					<td>
						<span class="badge" class:good={w.status === 'WITHDRAWAL_STATUS_PAID'} class:urgent={w.status === 'WITHDRAWAL_STATUS_FAILED'}>{withdrawalLabel[w.status] ?? w.status}</span>
						{#if w.failureReason}<br /><span class="hint">{w.failureReason}</span>{/if}
					</td>
					<td>
						{#if w.status === 'WITHDRAWAL_STATUS_REQUESTED'}
							<form method="POST" action="?/cancel" use:enhance>
								<input type="hidden" name="id" value={w.id} /><button class="btn ghost">Batalkan</button>
							</form>
						{/if}
					</td>
				</tr>
			{:else}
				<tr><td colspan="4" class="muted">Belum ada penarikan.</td></tr>
			{/each}
		</tbody>
	</table>
</section>
<section class="card">
	<h2>Ajukan penarikan</h2>
	{#if withdrawable < min || withdrawable === 0}
		<p class="muted">Belum ada dana yang bisa ditarik{min ? ` (minimal ${formatRupiah(min)})` : ''}.</p>
	{:else}
		<form method="POST" action="?/withdraw" use:enhance={async ({ cancel }) => { if (!(await confirmDialog('Ajukan penarikan ini ke rekening pencairan Anda?'))) cancel(); }} class="row">
			<div class="grow">
				<label for="amount">Jumlah (Rp)</label>
				<input id="amount" name="amount" inputmode="numeric" data-filter="money" maxlength="12" required value={String(withdrawable)} aria-describedby="amount-hint" />
				<p class="hint" id="amount-hint">Minimal {formatRupiah(min)}, paling banyak {formatRupiah(withdrawable)}. Bisa dibatalkan sebelum diproses.</p>
			</div>
			<button class="btn">Ajukan</button>
		</form>
	{/if}
	{#if o.nextPayoutDate && o.nextCutoffAt}
		<p class="hint">
			Diajukan sebelum {formatDate(o.nextCutoffAt, tz)} pukul {formatTime(o.nextCutoffAt, tz)}, ditransfer {formatDate(o.nextPayoutDate + 'T12:00:00Z', tz)}.
			Dana tiket bisa ditarik {o.policy?.holdDaysAfterEvent ?? 0} hari setelah acara selesai.
		</p>
	{/if}
</section>
</div>

<style>
	.grow { width: 100%; }
	form.row { display: grid; gap: var(--space-3); }
	h2 { font-size: var(--text-lg); }
</style>
