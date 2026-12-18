<script lang="ts">
	import NumberField from '@golan/ui/NumberField.svelte';
	import DateTime from '@golan/ui/DateTime.svelte';
	import Icon from '@golan/ui/Icon.svelte';
	import { confirmDialog } from '@golan/ui/confirm';
	import { enhance } from '$app/forms';
	import { bpsToPercent, feeFor, percentToBps, rupiahInput } from '#lib/admin.ts';
	import { formatRupiah, formatShort } from '@golan/ui/format';
	let { data } = $props();
	// svelte-ignore state_referenced_locally
	let percent = $state(bpsToPercent(data.fee.bps ?? 0));
	// svelte-ignore state_referenced_locally
	let flat = $state(data.fee.flat?.idr ?? '0');
	let when = $state<'now' | 'later'>('now');
	let from = $state('');
	let busy = $state(false);
	const preview = $derived.by(() => {
		const bps = percentToBps(percent), f = rupiahInput(flat || '0');
		return bps === null || f === null ? null : feeFor(100_000, 1, bps, f);
	});
	const now = $derived(data.fee.id);
	const upcoming = $derived(data.fees.filter((f) => Date.parse(f.effectiveFrom) > Date.now()).reverse());
	const past = $derived(data.fees.filter((f) => Date.parse(f.effectiveFrom) <= Date.now()));
	const label = (f: { bps?: number; flat?: { idr: string } }) => `${bpsToPercent(f.bps ?? 0)}%${Number(f.flat?.idr) ? ` + ${formatRupiah(f.flat?.idr)} per tiket` : ''}`;
	// Each past entry ran until the next one took over.
	const until = (i: number) => (i === 0 ? null : past[i - 1].effectiveFrom);
</script>

<svelte:head><title>Biaya platform — Admin Golan Event</title></svelte:head>

<h1>Biaya platform</h1>
<p class="muted">Dipotong dari bagian penyelenggara untuk setiap tiket berbayar. Pembeli tidak membayar tambahan, dan tiket gratis tidak dikenai biaya.</p>

<div class="top">
	<section class="card now">
		<span class="tag"><Icon name="check" size={14} /> Berlaku sekarang</span>
		<strong class="display big">{bpsToPercent(data.fee.bps ?? 0)}%</strong>
		<p class="plus">{Number(data.fee.flat?.idr) ? `ditambah ${formatRupiah(data.fee.flat?.idr)} per tiket` : 'tanpa biaya tambahan per tiket'}</p>
		<p class="hint">Mulai {formatShort(data.fee.effectiveFrom)} · diatur {data.names[data.fee.updatedBy ?? ''] ?? 'Sistem'}</p>
		{#if upcoming.length}
			<ul class="next">
				{#each upcoming as f (f.id)}
					<li>
						<span class="when"><Icon name="clock" size={15} /> {formatShort(f.effectiveFrom)}</span>
						<strong>{label(f)}</strong>
						<form method="POST" action="?/cancel" use:enhance={async ({ cancel }) => { if (!(await confirmDialog('Batalkan jadwal biaya ini?'))) cancel(); }}>
							<input type="hidden" name="id" value={f.id} />
							<button class="btn ghost sm">Batalkan</button>
						</form>
					</li>
				{/each}
			</ul>
		{/if}
	</section>

	<section class="card">
		<h2>Ubah biaya</h2>
		<form method="POST" action="?/set" use:enhance={async ({ cancel }) => {
			if (!(await confirmDialog(when === 'now' ? 'Ubah biaya platform untuk semua pesanan baru?' : 'Jadwalkan biaya baru ini?'))) return cancel();
			busy = true;
			return async ({ update }) => { await update({ reset: false }); busy = false; };
		}}>
			<div class="row fields">
				<div class="field"><label for="percent">Persentase dari total (%)</label><input id="percent" name="percent" inputmode="decimal" data-filter="percent" maxlength="5" required bind:value={percent} /></div>
				<div class="field"><label for="flat">Tambahan per tiket (Rp)</label><NumberField id="flat" name="flat" money bare max={999999999} bind:value={flat} /></div>
			</div>
			<p class="hint" aria-live="polite">
				{#if preview === null}Periksa isian di atas.{:else}Contoh: tiket Rp100.000 jadi biaya {formatRupiah(preview)}, penyelenggara menerima {formatRupiah(100_000 - preview)}.{/if}
			</p>
			<fieldset class="starts">
				<legend>Mulai berlaku</legend>
				<label class="opt"><input type="radio" name="when" value="now" bind:group={when} /> Sekarang <small>pesanan berikutnya, paling lambat 30 detik</small></label>
				<label class="opt"><input type="radio" name="when" value="later" bind:group={when} /> Pada waktu tertentu <small>pesanan sebelum itu memakai biaya lama</small></label>
				{#if when === 'later'}
					<div class="field"><label for="from">Tanggal dan jam (WIB)</label><DateTime id="from" name="from" bind:value={from} required placeholder="Pilih waktu" /></div>
				{/if}
			</fieldset>
			<button class="btn" disabled={busy}>{busy ? 'Menyimpan…' : when === 'now' ? 'Simpan dan berlakukan' : 'Jadwalkan'}</button>
		</form>
	</section>
</div>

<section class="card">
	<h2>Riwayat</h2>
	<p class="hint">Pesanan memakai biaya yang berlaku saat dipesan, jadi perubahan tidak mengubah pesanan lama.</p>
	<ol class="hist">
		{#each past as f, i (f.id)}
			<li class:cur={f.id === now}>
				<span class="dot" aria-hidden="true"></span>
				<div class="what"><strong>{label(f)}</strong>{#if f.id === now}<span class="tag sm">Sekarang</span>{/if}</div>
				<div class="meta">{formatShort(f.effectiveFrom)}{until(i) ? ` – ${formatShort(until(i)!)}` : ' – sekarang'}</div>
				<div class="by">Diatur {data.names[f.updatedBy ?? ''] ?? 'Sistem'} · {formatShort(f.updatedAt ?? f.effectiveFrom)}</div>
			</li>
		{/each}
	</ol>
</section>

<style>
	.top { display: grid; gap: var(--space-4); grid-template-columns: repeat(auto-fit, minmax(min(100%, 22rem), 1fr)); align-items: start; margin-bottom: var(--space-4); }
	.top > .card { margin: 0; }
	.fields > * { flex: 1; min-width: 160px; }
	.now { display: grid; gap: var(--space-1); background: var(--color-primary-soft); }
	.tag { display: inline-flex; align-items: center; gap: 4px; justify-self: start; padding: 2px 10px; border-radius: 999px; background: var(--color-text); color: var(--color-bg); font-size: var(--text-xs); font-weight: var(--weight-bold); }
	.tag.sm { padding: 1px 8px; }
	.big { font-size: 3.5rem; line-height: 1; margin-top: var(--space-2); }
	.plus { margin: 0; font-weight: var(--weight-bold); }
	.now .hint { margin: 0; }
	.next { list-style: none; margin: var(--space-3) 0 0; padding: var(--space-3) 0 0; border-top: 2px dashed var(--color-border); display: grid; gap: var(--space-2); }
	.next li { display: flex; flex-wrap: wrap; align-items: center; gap: var(--space-2) var(--space-3); }
	.when { display: inline-flex; align-items: center; gap: 4px; color: var(--color-text-muted); font-size: var(--text-sm); }
	.next form { margin-left: auto; }
	.sm { padding: 4px 12px; min-height: 0; }
	.starts { border: 0; padding: 0; margin: var(--space-3) 0; display: grid; gap: var(--space-2); }
	.starts legend { font-weight: var(--weight-bold); padding: 0; margin-bottom: var(--space-1); }
	.opt { display: flex; flex-wrap: wrap; align-items: center; gap: var(--space-1) var(--space-2); cursor: pointer; font-weight: var(--weight-bold); }
	.opt input { flex: none; width: 18px; height: 18px; min-height: 0; padding: 0; margin: 0; accent-color: var(--color-text); }
	.opt small { color: var(--color-text-muted); font-weight: normal; font-size: var(--text-sm); }
	.hist { list-style: none; margin: var(--space-3) 0 0; padding: 0 0 0 var(--space-4); position: relative; display: grid; gap: var(--space-3); }
	.hist::before { content: ''; position: absolute; left: 5px; top: 6px; bottom: 6px; width: 2px; background: var(--color-border); }
	.hist li { position: relative; display: grid; grid-template-columns: 1fr auto; gap: 0 var(--space-3); }
	.dot { position: absolute; left: calc(-1 * var(--space-4) - 1px); top: 6px; width: 12px; height: 12px; border-radius: 50%; background: var(--color-surface); border: 2px solid var(--color-text); }
	.cur .dot { background: var(--kuning); }
	.what { display: flex; align-items: center; gap: var(--space-2); }
	.meta { color: var(--color-text-muted); font-size: var(--text-sm); text-align: right; }
	.by { grid-column: 1 / -1; color: var(--color-text-muted); font-size: var(--text-xs); }
	@media (max-width: 540px) { .hist li { grid-template-columns: 1fr; } .meta { text-align: left; } }
</style>
