<script lang="ts">
	import { confirmDialog } from '@golan/ui/confirm';
	import { enhance } from '$app/forms';
	import { bpsToPercent, feeFor, percentToBps, rupiahInput } from '#lib/admin.ts';
	import { formatRupiah, formatShort } from '@golan/ui/format';
	let { data, form } = $props();
	// svelte-ignore state_referenced_locally
	let percent = $state(bpsToPercent(data.fee.bps ?? 0));
	// svelte-ignore state_referenced_locally
	let flat = $state(data.fee.flat?.idr ?? '0');
	const preview = $derived.by(() => {
		const bps = percentToBps(percent), f = rupiahInput(flat || '0');
		return bps === null || f === null ? null : feeFor(100_000, 1, bps, f);
	});
</script>

<svelte:head><title>Biaya platform — Admin Golan Event</title></svelte:head>

<h1>Biaya platform</h1>
<p class="muted">Dipotong dari bagian penyelenggara untuk setiap tiket berbayar. Pembeli tidak membayar tambahan, dan tiket gratis tidak dikenai biaya.</p>
{#if form?.error}<p class="alert error" role="alert">{form.error}</p>{:else if form?.ok}<p class="alert ok" role="status">Biaya baru berlaku untuk pesanan berikutnya (paling lambat 30 detik).</p>{/if}

<section class="card">
	<form method="POST" action="?/set" use:enhance={async ({ cancel }) => { if (!(await confirmDialog('Ubah biaya platform untuk semua pesanan baru?'))) cancel(); }}>
		<div class="row fields">
			<div class="field"><label for="percent">Persentase dari total (%)</label><input id="percent" name="percent" inputmode="decimal" data-filter="percent" maxlength="5" required bind:value={percent} /></div>
			<div class="field"><label for="flat">Tambahan per tiket (Rp)</label><input id="flat" name="flat" inputmode="numeric" data-filter="money" maxlength="9" bind:value={flat} /></div>
		</div>
		<p class="hint" aria-live="polite">
			{#if preview === null}Periksa isian di atas.{:else}Contoh: tiket Rp100.000 jadi biaya {formatRupiah(preview)}, penyelenggara menerima {formatRupiah(100_000 - preview)}.{/if}
		</p>
		<button class="btn">Simpan</button>
	</form>
	{#if data.fee.updatedAt}
		<p class="hint">Terakhir diubah {formatShort(data.fee.updatedAt)} oleh {data.fee.updatedBy}.</p>
	{/if}
</section>

<style>
	.fields > * { flex: 1; min-width: 200px; }
</style>
