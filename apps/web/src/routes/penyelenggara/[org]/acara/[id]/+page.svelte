<script lang="ts">
	import { enhance } from '$app/forms';
	import EventFields from '#lib/components/EventFields.svelte';
	import Icon from '@golan/ui/Icon.svelte';
	import { formatPrice, formatRupiah, formatShort, isoToLocal, orderLabel } from '@golan/ui/format';
	let { data, form } = $props();
	const ev = $derived(data.ev);
	const tz = $derived(ev.timezone || 'Asia/Jakarta');
	const draft = $derived(ev.status === 'EVENT_STATUS_DRAFT');
	const live = $derived(ev.status === 'EVENT_STATUS_PUBLISHED');
</script>

<svelte:head><title>{ev.title} — Kelola acara</title></svelte:head>

<div class="row head">
	<h1>{ev.title}</h1>
	<span class="badge {live ? 'good' : draft ? '' : 'urgent'}">{live ? 'Tayang' : draft ? 'Draf' : 'Dibatalkan'}</span>
</div>
{#if form?.error}<p class="alert error" role="alert">{form.error}</p>{/if}
{#if form?.ok}<p class="alert ok" role="status">{form.ok}</p>{/if}

{#if ev.status === 'EVENT_STATUS_HIDDEN'}
	<p class="alert error" role="alert">
		Acara ini disembunyikan oleh admin Golan Event dan tidak bisa dibeli. Alasan: {ev.moderationReason}
	</p>
{/if}

<div class="row">
	<a class="btn ghost" href="/acara/{ev.slug}">Lihat halaman publik</a>
	<a class="btn ghost" href="/penyelenggara/{ev.organizationId}/acara/{ev.id}/checkin"><Icon name="scan" size={18} /> Check-in</a>
	<a class="btn ghost" href="/penyelenggara/{ev.organizationId}/acara/{ev.id}/peserta"><Icon name="users" size={18} /> Peserta</a>
	{#if draft}
		<form method="POST" action="?/publish" use:enhance><button class="btn">Tayangkan</button></form>
	{/if}
	{#if ev.status !== 'EVENT_STATUS_CANCELLED'}
		<form method="POST" action="?/cancel" use:enhance={({ cancel }) => { if (!confirm('Batalkan acara ini? Pembeli akan diberi tahu.')) cancel(); }}>
			<button class="btn danger">Batalkan acara</button>
		</form>
	{/if}
</div>

{#if data.sales}
	<section class="card stack">
		<h2>Penjualan</h2>
		<div class="row stats">
			<div><p class="muted">Tiket terjual</p><strong>{data.sales.ticketsSold ?? 0}</strong></div>
			<div><p class="muted">Pendapatan kotor</p><strong>{formatRupiah(data.sales.gross?.idr)}</strong></div>
		</div>
		{#if data.sales.orders?.length}
			<div class="scroll">
				<table>
					<thead><tr><th>Pembeli</th><th>Tiket</th><th>Total</th><th>Status</th><th>Tanggal</th></tr></thead>
					<tbody>
						{#each data.sales.orders as o (o.id)}
							<tr>
								<td>{o.buyerName}<br /><span class="muted">{o.buyerEmail}</span></td>
								<td>{o.quantity}× {o.tierName}</td>
								<td>{formatRupiah(o.total?.idr)}</td>
								<td>{orderLabel(o.status).text}</td>
								<td>{formatShort(o.createdAt, tz)}</td>
							</tr>
						{/each}
					</tbody>
				</table>
			</div>
			{#if data.sales.nextPageToken}<a href="?halaman={encodeURIComponent(data.sales.nextPageToken)}">Pesanan sebelumnya <Icon name="arrow-right" size={16} /></a>{/if}
		{:else}
			<p class="muted">Belum ada pesanan.</p>
		{/if}
	</section>
{/if}

{#if data.promos}
	<section class="card stack">
		<h2>Kode promo</h2>
		{#each data.promos as p (p.id)}
			<p class="row spread"><strong>{p.code}</strong><span>{p.percentBps ? `${p.percentBps / 100}%` : formatRupiah(p.amountOff?.idr)} · terpakai {p.used}/{p.maxUses}</span></p>
		{:else}
			<p class="muted">Belum ada kode promo.</p>
		{/each}
		<form method="POST" action="?/promo" use:enhance class="cols">
			<div class="field"><label for="pcode">Kode</label><input id="pcode" name="code" required data-filter="code" maxlength="32" pattern="[A-Za-z0-9_\-]{'{3,32}'}" placeholder="HEMAT10" /></div>
			<div class="field">
				<label for="pkind">Jenis</label>
				<select id="pkind" name="kind"><option value="percent">Persen (%)</option><option value="amount">Potongan (Rp)</option></select>
			</div>
			<div class="field"><label for="pvalue">Nilai</label><input id="pvalue" name="value" type="number" min="1" required /></div>
			<div class="field"><label for="pmax">Kuota pemakaian</label><input id="pmax" name="maxUses" type="number" min="1" required /></div>
			<div class="field"><label for="pstart">Mulai</label><input id="pstart" name="startsAt" type="datetime-local" required /></div>
			<div class="field"><label for="pend">Selesai</label><input id="pend" name="endsAt" type="datetime-local" required /></div>
			<button class="btn">Buat kode promo</button>
		</form>
		<p class="hint">Waktu mengikuti zona acara. Potongan tidak bisa melebihi harga pesanan.</p>
	</section>
{/if}

<section class="card">
	<h2>Tiket</h2>
	{#if live}<p class="hint">Setelah tayang, harga tidak bisa diubah dan kuota hanya bisa ditambah.</p>{/if}
	{#each ev.tiers ?? [] as t (t.id)}
		<details class="tier">
			<summary><strong>{t.name}</strong> · {formatPrice(t.price?.idr)} · kuota {t.quota}</summary>
			<form method="POST" action="?/tier" use:enhance class="cols">
				<input type="hidden" name="id" value={t.id} />
				{@render tierFields(t)}
				<button class="btn soft">Simpan</button>
			</form>
			{#if draft}
				<form method="POST" action="?/deleteTier" use:enhance>
					<input type="hidden" name="id" value={t.id} />
					<button class="btn danger">Hapus tiket</button>
				</form>
			{/if}
		</details>
	{/each}
	{#if ev.status !== 'EVENT_STATUS_CANCELLED'}
		<details class="tier" open={!ev.tiers?.length}>
			<summary><strong>Tambah jenis tiket</strong></summary>
			<form method="POST" action="?/tier" use:enhance class="cols">{@render tierFields()}<button class="btn">Tambah</button></form>
		</details>
	{/if}
</section>

<section class="card">
	<h2>Detail acara</h2>
	<form method="POST" action="?/update" use:enhance={() => ({ update }) => update({ reset: false })}>
		<EventFields {ev} cover={data.cover} />
		<button class="btn">Simpan perubahan</button>
	</form>
</section>

{#snippet tierFields(t?: (typeof ev.tiers)[number])}
	{@const k = t?.id ?? 'new'}
	<div class="field"><label for="name-{k}">Nama</label><input id="name-{k}" name="name" required value={t?.name ?? ''} /></div>
	<div class="field"><label for="price-{k}">Harga (Rp, 0 = gratis)</label><input id="price-{k}" name="price" type="number" min="0" max="10000000" step="1000" required value={t?.price?.idr ?? '0'} readonly={live && !!t} /></div>
	<div class="field"><label for="quota-{k}">Kuota</label><input id="quota-{k}" name="quota" type="number" min={live && t ? t.quota : 1} required value={t?.quota ?? 100} /></div>
	<div class="field"><label for="limit-{k}">Maks. per akun (0 = bawaan)</label><input id="limit-{k}" name="perAccountLimit" type="number" min="0" max="10" value={t?.perAccountLimit ?? 0} /></div>
	<div class="field"><label for="ss-{k}">Penjualan dibuka</label><input id="ss-{k}" name="saleStartsAt" type="datetime-local" value={isoToLocal(t?.saleStartsAt, tz)} /></div>
	<div class="field"><label for="se-{k}">Penjualan ditutup</label><input id="se-{k}" name="saleEndsAt" type="datetime-local" value={isoToLocal(t?.saleEndsAt, tz)} /></div>
	<div class="field wide"><label for="desc-{k}">Keterangan</label><input id="desc-{k}" name="description" value={t?.description ?? ''} /></div>
{/snippet}

<style>
	.stats > div { min-width: 10rem; }
	.stats p { margin: 0; font-size: var(--text-xs); }
	.stats strong { font-size: var(--text-lg); }
	.scroll { overflow-x: auto; }
	.head { justify-content: space-between; }
	section { margin-top: var(--space-4); }
	.row form { margin: 0; }
	.tier { border-top: 1px solid var(--color-border); padding-block: var(--space-3); }
	summary { cursor: pointer; min-height: var(--tap-min); display: flex; align-items: center; gap: var(--space-2); }
	.spread { justify-content: space-between; }
	.cols { display: grid; gap: var(--space-3); grid-template-columns: repeat(auto-fit, minmax(200px, 1fr)); align-items: end; margin-block: var(--space-3); }
	.cols :global(.field) { margin: 0; }
	.wide { grid-column: 1 / -1; }
</style>
