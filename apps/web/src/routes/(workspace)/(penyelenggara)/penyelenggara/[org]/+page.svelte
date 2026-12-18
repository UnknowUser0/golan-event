<script lang="ts">
	import Bars from '@golan/ui/Bars.svelte';
	import HBars from '@golan/ui/HBars.svelte';
	import Metric from '@golan/ui/Metric.svelte';
	import Pager from '@golan/ui/Pager.svelte';
	import { formatRupiah, formatShort, rupiahShort } from '@golan/ui/format';
	let { data } = $props();
	const b = $derived(data.orgBase);
	const owner = $derived(b.role === 'ROLE_OWNER');
	const approved = $derived(b.org.kycStatus === 'KYC_STATUS_APPROVED');
	const statusName: Record<string, string> = { EVENT_STATUS_DRAFT: 'Draf', EVENT_STATUS_PUBLISHED: 'Tayang', EVENT_STATUS_CANCELLED: 'Dibatalkan', EVENT_STATUS_HIDDEN: 'Disembunyikan' };
	const n = $derived((data.stats ? 2 : 0) + 1 + (data.balance ? 1 : 0));
	const live = $derived(data.events.filter((e) => e.status === 'EVENT_STATUS_PUBLISHED').length);
</script>

<svelte:head><title>Ringkasan — {b.org.name}</title></svelte:head>

{#if b.org.kycStatus === 'KYC_STATUS_PENDING'}
	<p class="alert" role="status">Organisasi Anda sedang diperiksa admin. Acara bisa dibuat setelah disetujui.</p>
{:else if !approved}
	<p class="alert error" role="status">Organisasi belum terverifikasi, jadi belum bisa membuat acara. {#if owner}<a href="/penyelenggara/{b.org.id}/pengaturan">Ajukan verifikasi di Pengaturan</a>.{/if}</p>
{/if}

<div class="metrics {n >= 4 ? 'm4' : n === 3 ? 'm3' : n === 2 ? 'm2' : ''}">
	{#if data.stats}
		<Metric icon="ticket" label="Tiket terjual" value={data.stats.tickets.toLocaleString('id-ID')} hint="Dari acara yang tayang" />
		<Metric icon="wallet" label="Penjualan kotor" value={rupiahShort(data.stats.gross)} hint="{formatRupiah(data.stats.gross)}, sebelum biaya platform" />
	{/if}
	<Metric icon="calendar" label="Acara tayang" value={live} hint={data.more ? `dari ${data.events.length} acara terbaru` : `${data.events.length} acara seluruhnya`} href="#acara" />
	{#if data.balance}<Metric icon="chart" label="Siap dicairkan" value={rupiahShort(data.balance.available?.idr)} hint="Tertahan {formatRupiah(data.balance.pending?.idr)}" href="/penyelenggara/{b.org.id}/keuangan" />{/if}
</div>

{#if data.stats}
	<div class="split even">
		<section class="card fill"><h2>Tiket terjual, 14 hari terakhir</h2><Bars title="Tiket terjual per hari" data={data.stats.daily} /></section>
		<section class="card fill"><h2>Penjualan per acara</h2><HBars title="Penjualan kotor per acara" data={data.stats.byEvent} format={rupiahShort} /></section>
	</div>
{/if}

<section class="card stack" id="acara">
	<div class="row spread">
		<h2>Acara</h2>
		{#if owner && approved}<a class="btn" href="/penyelenggara/{b.org.id}/acara/baru">Buat acara</a>{/if}
	</div>
	{#if data.rows.length}
		<div class="scroll">
			<table>
				<thead><tr><th>Judul</th><th>Tanggal</th><th>Status</th></tr></thead>
				<tbody>
					{#each data.rows as ev (ev.id)}
						<tr>
							<td><a href="/penyelenggara/{b.org.id}/acara/{ev.id}">{ev.title}</a></td>
							<td>{formatShort(ev.startsAt, ev.timezone)}</td>
							<td>{statusName[ev.status] ?? ev.status}</td>
						</tr>
					{/each}
				</tbody>
			</table>
		</div>
		<Pager next={data.next} nextHref={(t) => `?halaman=${encodeURIComponent(t)}#acara`} firstHref={data.first ? '?#acara' : undefined} label="Halaman acara" />
	{:else}
		<p class="muted">{approved ? 'Belum ada acara. Buat acara pertama Anda.' : 'Acara bisa dibuat setelah organisasi diverifikasi admin.'}</p>
	{/if}
</section>

<style>
	.fill { display: flex; flex-direction: column; }
	.fill :global(.hb) { flex: 1; }
	.fill h2 { font-size: var(--text-lg); }
	.spread { justify-content: space-between; }
	.scroll { overflow-x: auto; }
</style>
