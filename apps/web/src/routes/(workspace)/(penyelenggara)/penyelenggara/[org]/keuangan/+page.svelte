<script lang="ts">
	import NumberField from '@golan/ui/NumberField.svelte';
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

<div class="metrics {data.pending !== null ? 'm3' : 'm2'}">
	<Metric icon="wallet" label="Bisa ditarik sekarang" value={rupiahShort(withdrawable)} hint="{formatRupiah(withdrawable)}, setelah masa tahan acara" />
	<Metric icon="list" label="Sedang dalam penarikan" value={rupiahShort(o.reserved?.idr)} hint="{formatRupiah(o.reserved?.idr)}, menunggu tanggal cair" />
	{#if data.pending !== null}<Metric icon="calendar" label="Tertahan sampai acara selesai" value={rupiahShort(data.pending)} hint="{formatRupiah(data.pending)}, belum bisa ditarik" />{/if}
</div>

<div class="split">
<section class="card">
	<h2>Riwayat penarikan</h2>
	<div class="wds">
		{#each o.withdrawals ?? [] as w (w.id)}
			<div class="wd">
				<div>
					<strong class="display">{formatRupiah(w.amount?.idr)}</strong>
					<p class="muted">{formatShort(w.createdAt, tz)}</p>
					{#if w.failureReason}<p class="hint">{w.failureReason}</p>{/if}
				</div>
				<span class="badge" class:good={w.status === 'WITHDRAWAL_STATUS_PAID'} class:urgent={w.status === 'WITHDRAWAL_STATUS_FAILED'}>{withdrawalLabel[w.status] ?? w.status}</span>
				{#if w.status === 'WITHDRAWAL_STATUS_REQUESTED'}
					<form method="POST" action="?/cancel" use:enhance>
						<input type="hidden" name="id" value={w.id} /><button class="btn ghost sm">Batalkan</button>
					</form>
				{/if}
			</div>
		{:else}
			<p class="muted">Belum ada penarikan.</p>
		{/each}
	</div>
</section>
<section class="card">
	<h2>Ajukan penarikan</h2>
	{#if withdrawable < min || withdrawable === 0}
		<p class="muted">Belum ada dana yang bisa ditarik{min ? ` (minimal ${formatRupiah(min)})` : ''}.</p>
	{:else}
		<form method="POST" action="?/withdraw" use:enhance={async ({ cancel }) => { if (!(await confirmDialog('Ajukan penarikan ini ke rekening pencairan Anda?'))) cancel(); }} class="row">
			<div class="grow">
				<label for="amount">Jumlah (Rp)</label>
				<NumberField id="amount" name="amount" money bare required max={999999999999} value={String(withdrawable)} describedby="amount-hint" />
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
	.wds { display: grid; gap: var(--space-2); margin-top: var(--space-3); }
	.wd { display: flex; align-items: center; gap: var(--space-3); flex-wrap: wrap; justify-content: space-between; padding: var(--space-3); border: 2px solid var(--color-text); border-radius: 14px; background: var(--color-bg); }
	.wd p { margin: 0; font-size: var(--text-sm); }
	.wd form { margin: 0; }
</style>
