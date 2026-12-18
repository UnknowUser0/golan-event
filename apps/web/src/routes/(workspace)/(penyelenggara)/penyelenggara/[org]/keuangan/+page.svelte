<script lang="ts">
	import { confirmDialog } from '@golan/ui/confirm';
	import { enhance } from '$app/forms';
	import Icon from '@golan/ui/Icon.svelte';
	import { withdrawalLabel } from '#lib/admin.ts';
	import { formatDate, formatRupiah, formatShort, formatTime } from '@golan/ui/format';
	let { data, form } = $props();
	const o = $derived(data.overview);
	const tz = $derived(o.policy?.timezone ?? 'Asia/Jakarta');
	const withdrawable = $derived(Number(o.withdrawable?.idr ?? 0));
	const min = $derived(Number(o.policy?.minWithdrawalAmount?.idr ?? 0));
</script>

<svelte:head><title>Keuangan — {data.org.name}</title></svelte:head>

<p><a class="back" href="/penyelenggara/{data.org.id}"><Icon name="arrow-left" size={16} /> {data.org.name}</a></p>
<h1>Keuangan &amp; penarikan</h1>
{#if form?.error}<p class="alert error" role="alert">{form.error}</p>{:else if form?.ok}<p class="alert ok" role="status">Tersimpan.</p>{/if}

<section class="card">
	<div class="money">
		<div><p class="muted">Bisa ditarik sekarang</p><strong>{formatRupiah(withdrawable)}</strong></div>
		<div><p class="muted">Sedang dalam penarikan</p><strong>{formatRupiah(o.reserved?.idr)}</strong></div>
		{#if data.pending !== null}<div><p class="muted">Tertahan sampai acara selesai</p><strong>{formatRupiah(data.pending)}</strong></div>{/if}
	</div>
	{#if o.nextPayoutDate && o.nextCutoffAt}
		<p class="hint">
			Penarikan yang diajukan sebelum {formatDate(o.nextCutoffAt, tz)} pukul {formatTime(o.nextCutoffAt, tz)} ditransfer pada
			{formatDate(o.nextPayoutDate + 'T12:00:00Z', tz)}. Dana tiket bisa ditarik {o.policy?.holdDaysAfterEvent ?? 0} hari setelah acara selesai.
		</p>
	{/if}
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
</section>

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

<style>
	section { margin-top: var(--space-4); }
	.money { display: grid; gap: var(--space-4); grid-template-columns: repeat(auto-fit, minmax(180px, 1fr)); }
	.money strong { font-size: var(--text-lg, 1.25rem); }
	.grow { flex: 1; min-width: 220px; }
	form.row { align-items: start; }
	form.row .btn { margin-top: calc(var(--text-xs) * 1.5 + var(--space-1)); }
</style>
