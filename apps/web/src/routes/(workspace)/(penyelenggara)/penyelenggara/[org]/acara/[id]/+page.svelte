<script lang="ts">
	import { confirmDialog } from '@golan/ui/confirm';
	import NumberField from '@golan/ui/NumberField.svelte';
	import DateTime from '@golan/ui/DateTime.svelte';
	import Select from '@golan/ui/Select.svelte';
	import Disclosure from '@golan/ui/Disclosure.svelte';
	import { enhance } from '$app/forms';
	import EventFields from '#lib/components/EventFields.svelte';
	import { eventDays } from '#lib/days.ts';
	import Icon from '@golan/ui/Icon.svelte';
	import Metric from '@golan/ui/Metric.svelte';
	import OrderThumb from '#lib/components/OrderThumb.svelte';
	import { formatPrice, formatRupiah, formatShort, isoToLocal, orderLabel, rupiahShort } from '@golan/ui/format';
	let { data, form } = $props();
	const ev = $derived(data.ev);
	const tz = $derived(ev.timezone || 'Asia/Jakarta');
	const draft = $derived(ev.status === 'EVENT_STATUS_DRAFT');
	const live = $derived(ev.status === 'EVENT_STATUS_PUBLISHED');
	const days = $derived(eventDays(ev.startsAt, ev.endsAt, tz));
</script>

<svelte:head><title>{ev.title} — Kelola acara</title></svelte:head>

<header class="hero">
	<OrderThumb src={data.cover} id={ev.id} size="lg" />
	<div class="row head">
		<div>
			<h1 class="display">{ev.title}</h1>
			<p class="muted">{formatShort(ev.startsAt, tz)}</p>
		</div>
		<span class="badge {live ? 'good' : draft ? '' : 'urgent'}">{live ? 'Tayang' : draft ? 'Draf' : 'Dibatalkan'}</span>
	</div>
</header>

{#if ev.status === 'EVENT_STATUS_HIDDEN'}
	<p class="alert error" role="alert">
		Acara ini disembunyikan oleh admin Golan Event dan tidak bisa dibeli. Alasan: {ev.moderationReason}
	</p>
{/if}

<div class="row">
	<a class="btn ghost" href="/acara/{ev.id}">Lihat halaman publik</a>
	<a class="btn ghost" href="/penyelenggara/{ev.organizationId}/acara/{ev.id}/checkin"><Icon name="scan" size={18} /> Check-in</a>
	<a class="btn ghost" href="/penyelenggara/{ev.organizationId}/acara/{ev.id}/peserta"><Icon name="users" size={18} /> Peserta</a>
	{#if draft}
		<form method="POST" action="?/publish" use:enhance><button class="btn">Tayangkan</button></form>
	{/if}
	{#if ev.status !== 'EVENT_STATUS_CANCELLED'}
		<form method="POST" action="?/cancel" use:enhance={async ({ cancel }) => { if (!(await confirmDialog('Batalkan acara ini? Pembeli akan diberi tahu.'))) cancel(); }}>
			<button class="btn danger">Batalkan acara</button>
		</form>
	{/if}
</div>

{#if data.sales}
	<section class="card stack">
		<h2>Penjualan</h2>
		<div class="metrics m2">
			<Metric icon="ticket" label="Tiket terjual" value={(data.sales.ticketsSold ?? 0).toLocaleString('id-ID')} />
			<Metric icon="wallet" label="Pendapatan kotor" value={rupiahShort(data.sales.gross?.idr)} hint={formatRupiah(data.sales.gross?.idr)} />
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
			<p class="row spread promo"><strong class="code">{p.code}</strong><span>{p.percentBps ? `${p.percentBps / 100}%` : formatRupiah(p.amountOff?.idr)} · terpakai {p.used}/{p.maxUses}</span></p>
		{:else}
			<p class="muted">Belum ada kode promo.</p>
		{/each}
		<form method="POST" action="?/promo" use:enhance class="cols">
			<div class="field"><label for="pcode">Kode</label><input id="pcode" name="code" required data-filter="code" maxlength="32" pattern="[A-Za-z0-9_\-]{'{3,32}'}" placeholder="HEMAT10" /></div>
			<div class="field">
				<label for="pkind">Jenis</label>
				<Select id="pkind" name="kind" value="percent" options={[{ value: 'percent', label: 'Persen (%)' }, { value: 'amount', label: 'Potongan (Rp)' }]} />
			</div>
			<div class="field"><label for="pvalue">Nilai</label><NumberField id="pvalue" name="value" min={1} required /></div>
			<div class="field"><label for="pmax">Kuota pemakaian</label><NumberField id="pmax" name="maxUses" min={1} required /></div>
			<div class="field"><label for="pstart">Mulai</label><DateTime id="pstart" name="startsAt" required /></div>
			<div class="field"><label for="pend">Selesai</label><DateTime id="pend" name="endsAt" required /></div>
			<button class="btn">Buat kode promo</button>
		</form>
		<p class="hint">Waktu mengikuti zona acara. Potongan tidak bisa melebihi harga pesanan.</p>
	</section>
{/if}

<section class="card">
	<h2>Tiket</h2>
	{#if live}<p class="hint">Setelah tayang, harga tidak bisa diubah dan kuota hanya bisa ditambah.</p>{/if}
	{#each ev.tiers ?? [] as t (t.id)}
		<Disclosure class="tier">
			{#snippet title()}<strong>{t.name}</strong> · {formatPrice(t.price?.idr)} · kuota {t.quota}{/snippet}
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
		</Disclosure>
	{/each}
	{#if ev.status !== 'EVENT_STATUS_CANCELLED'}
		<Disclosure class="tier" open={!ev.tiers?.length} title="Tambah jenis tiket">
			<form method="POST" action="?/tier" use:enhance class="cols">{@render tierFields()}<button class="btn">Tambah</button></form>
		</Disclosure>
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
	<div class="field"><label for="price-{k}">Harga (Rp, 0 = gratis)</label><NumberField id="price-{k}" name="price" money min={0} max={10000000} step={1000} required value={String(t?.price?.idr ?? '0')} readonly={live && !!t} /></div>
	<div class="field"><label for="quota-{k}">Kuota</label><NumberField id="quota-{k}" name="quota" min={live && t ? Number(t.quota) : 1} required value={String(t?.quota ?? 100)} /></div>
	<div class="field"><label for="limit-{k}">Maks. per akun (0 = bawaan)</label><NumberField id="limit-{k}" name="perAccountLimit" min={0} max={10} value={String(t?.perAccountLimit ?? 0)} /></div>
	{#if days > 1}
		<div class="field">
			<label for="day-{k}">Berlaku untuk</label>
			{#if live && t}
				<input type="hidden" name="day" value={t.day ?? 0} />
				<p class="muted">{t.day ? `Hanya hari ke-${t.day}` : 'Semua hari'}, tidak bisa diubah setelah dijual.</p>
			{:else}
				<Select id="day-{k}" name="day" value={String(t?.day ?? 0)} options={[{ value: '0', label: 'Semua hari' }, ...Array.from({ length: days }, (_, i) => ({ value: String(i + 1), label: `Hanya hari ke-${i + 1}` }))]} />
			{/if}
		</div>
	{/if}
	<div class="field"><label for="ss-{k}">Penjualan dibuka</label><DateTime id="ss-{k}" name="saleStartsAt" value={isoToLocal(t?.saleStartsAt, tz)} /></div>
	<div class="field"><label for="se-{k}">Penjualan ditutup</label><DateTime id="se-{k}" name="saleEndsAt" value={isoToLocal(t?.saleEndsAt, tz)} /></div>
	<div class="field wide"><label for="desc-{k}">Keterangan</label><input id="desc-{k}" name="description" value={t?.description ?? ''} /></div>
{/snippet}

<style>
	.hero { display: grid; gap: var(--space-3); margin-bottom: var(--space-4); }
	.hero h1 { margin: 0; }
	.hero p { margin: 2px 0 0; }
	.promo { align-items: center; padding: var(--space-2) var(--space-3); border: 2px dashed var(--color-text); border-radius: 12px; margin: 0; }
	.code { padding: 2px 10px; border-radius: 8px; background: var(--kuning); color: var(--tinta); letter-spacing: 0.04em; }
	.scroll { overflow-x: auto; }
	.head { justify-content: space-between; align-items: flex-start; }
	.row form { margin: 0; }
	:global(.tier) { border-top: 1px solid var(--color-border); padding-block: var(--space-3); }
	.spread { justify-content: space-between; }
	.cols { display: flex; flex-wrap: wrap; gap: var(--space-3); align-items: end; margin-block: var(--space-3); }
	/* Fields grow to fill each row, so a short last row never leaves a hole. */
	.cols :global(.field) { margin: 0; flex: 1 1 200px; }
	.cols > :global(.btn) { flex: none; }
	.wide { grid-column: 1 / -1; }
</style>
