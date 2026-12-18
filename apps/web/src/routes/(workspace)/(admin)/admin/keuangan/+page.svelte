<script lang="ts">
	import Metric from '@golan/ui/Metric.svelte';
	import Bars from '@golan/ui/Bars.svelte';
	import HBars from '@golan/ui/HBars.svelte';
	import { formatRupiah, rupiahShort } from '@golan/ui/format';
	let { data } = $props();
	const label: Record<number, string> = { 7: '7 hari', 30: '30 hari', 90: '90 hari', 365: '12 bulan' };
	// Up to 90 columns read fine; a year is shown by month.
	const buckets = $derived.by(() => {
		const monthly = data.days >= 365;
		const m = new Map<string, { label: string; gross: number; fee: number; hint: string }>();
		for (const d of data.series) {
			const key = monthly ? d.date.slice(0, 7) : d.date;
			const t = new Date(`${d.date}T12:00:00+07:00`);
			const cur = m.get(key) ?? {
				label: monthly ? t.toLocaleDateString('id-ID', { month: 'short' }) : `${t.getDate()}/${t.getMonth() + 1}`,
				gross: 0, fee: 0,
				hint: monthly ? t.toLocaleDateString('id-ID', { month: 'long', year: 'numeric' }) : t.toLocaleDateString('id-ID', { weekday: 'long', day: 'numeric', month: 'long' })
			};
			cur.gross += d.gross; cur.fee += d.fee;
			m.set(key, cur);
		}
		return [...m.values()];
	});
	const delta = (cur: number, prev: number) => (prev === 0 ? (cur === 0 ? '' : 'baru') : `${cur >= prev ? '+' : ''}${Math.round(((cur - prev) / prev) * 100)}%`);
	const vs = (cur: number, prev: number, fmt: (n: number) => string) => {
		const d = delta(cur, prev);
		return d ? `${d} dari periode sebelumnya (${fmt(prev)})` : 'Sama dengan periode sebelumnya';
	};
	const n = $derived(data.now);
	const b = $derived(data.before);
	const rate = $derived(n.gross ? ((n.fee / n.gross) * 100).toFixed(1).replace('.', ',') : '0');
	const avg = $derived(n.orders ? Math.round(n.gross / n.orders) : 0);
	const int = (x: number) => x.toLocaleString('id-ID');
	const rows = (list: { name: string; gross: number }[]) => list.map((e) => ({ label: e.name || 'Tanpa nama', value: e.gross }));
</script>

<svelte:head><title>Keuangan — Admin Golan Event</title></svelte:head>

<header class="head">
	<div>
		<h1>Keuangan platform</h1>
		<p class="muted">Dari pesanan yang sudah dibayar. Hari dihitung menurut WIB.</p>
	</div>
	<nav class="seg" aria-label="Periode">
		{#each data.periods as p (p)}
			<a href="?hari={p}" class:on={p === data.days} aria-current={p === data.days ? 'true' : undefined} data-sveltekit-noscroll>{label[p]}</a>
		{/each}
	</nav>
</header>

<div class="metrics m3">
	<Metric icon="wallet" label="Pendapatan platform" value={formatRupiah(n.fee)} hint={vs(n.fee, b.fee, formatRupiah)} />
	<Metric icon="chart" label="Total transaksi" value={formatRupiah(n.gross)} hint={vs(n.gross, b.gross, formatRupiah)} />
	<Metric icon="ticket" label="Tiket terjual" value={int(n.tickets)} hint="{int(n.orders)} pesanan · {vs(n.tickets, b.tickets, int)}" />
	<Metric icon="percent" label="Porsi platform" value="{rate}%" hint="Pendapatan platform dibagi total transaksi" />
	<Metric icon="users" label="Nilai rata-rata pesanan" value={formatRupiah(avg)} hint="Pesanan berbayar saja" />
	<Metric icon="alert" label="Dikembalikan ke pembeli" value={formatRupiah(n.refunded)} hint="{int(n.refunds)} pesanan · {int(n.unpaid)} pesanan tidak dibayar" />
</div>

<div class="split even">
	<section class="card"><h2>Total transaksi</h2><Bars title="Total transaksi per {data.days >= 365 ? 'bulan' : 'hari'}" data={buckets.map((x) => ({ label: x.label, value: x.gross, hint: x.hint }))} format={rupiahShort} /></section>
	<section class="card"><h2>Pendapatan platform</h2><Bars title="Pendapatan platform per {data.days >= 365 ? 'bulan' : 'hari'}" data={buckets.map((x) => ({ label: x.label, value: x.fee, hint: x.hint }))} format={rupiahShort} /></section>
</div>

<div class="split even">
	<section class="card fill"><h2>Acara terlaris</h2><HBars title="Acara dengan transaksi terbesar" data={rows(data.events)} format={rupiahShort} /></section>
	<section class="card fill">
		<h2>Penyelenggara terbesar</h2>
		<HBars title="Penyelenggara dengan transaksi terbesar" data={data.orgs.map((o) => ({ label: o.name, value: o.gross, href: `/o/${o.id}` }))} format={rupiahShort} />
	</section>
</div>

<section class="card flow">
	<h2>Arus dana</h2>
	<dl>
		<div><dt>Diterima dari pembeli</dt><dd>{formatRupiah(n.gross)}</dd></div>
		<div><dt>Untuk penyelenggara</dt><dd>{formatRupiah(n.gross - n.fee)}</dd></div>
		<div><dt>Untuk platform</dt><dd>{formatRupiah(n.fee)}</dd></div>
		<div><dt>Pencairan sedang berjalan</dt><dd>{formatRupiah(data.payouts.amount)} <small class="muted">({data.payouts.count} batch)</small></dd></div>
		<div><dt>Pendapatan platform sejak awal</dt><dd>{formatRupiah(data.lifetime)}</dd></div>
	</dl>
	<p class="hint">Dana penyelenggara baru bisa ditarik setelah acara selesai ditambah masa tahan. Rinciannya ada di halaman Pencairan.</p>
</section>

<style>
	.head { display: flex; flex-wrap: wrap; align-items: flex-start; justify-content: space-between; gap: var(--space-4); margin-bottom: var(--space-4); }
	.head > div { flex: 1 1 18rem; }
	.head h1 { margin: 0 0 var(--space-2); }
	.head p { margin: 0; }
	.seg { display: inline-flex; gap: 2px; padding: 3px; border: 2px solid var(--color-text); border-radius: 999px; background: var(--color-surface); }
	.seg a { padding: 6px 14px; border-radius: 999px; color: inherit; text-decoration: none; font-weight: var(--weight-bold); font-size: var(--text-sm); }
	.seg a.on { background: var(--color-text); color: var(--color-bg); }
	.seg a:not(.on):hover { background: var(--color-primary-soft); }
	.card h2 { font-size: var(--text-lg); }
	.fill { display: flex; flex-direction: column; }
	.fill :global(.hb) { flex: 1; height: auto; }
	.flow dl { margin: 0; display: grid; }
	.flow dl > div { display: flex; flex-wrap: wrap; justify-content: space-between; gap: var(--space-1) var(--space-3); padding: var(--space-2) 0; border-top: 1px solid var(--color-border); }
	.flow dl > div:first-child { border-top: 0; }
	.flow dt { color: var(--color-text-muted); }
	.flow dd { margin: 0; font-weight: var(--weight-bold); font-variant-numeric: tabular-nums; }
</style>
