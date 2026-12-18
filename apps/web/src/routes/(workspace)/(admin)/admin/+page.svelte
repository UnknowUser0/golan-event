<script lang="ts">
	import Icon from '@golan/ui/Icon.svelte';
	import Bars from '@golan/ui/Bars.svelte';
	import { formatRupiah, formatShort, rupiahShort } from '@golan/ui/format';
	import { can } from '#lib/workspaces.ts';
	let { data } = $props();
	// What waits for a person, in the order of how time-sensitive it is.
	const queues = $derived([
		{ href: '/admin/payout', icon: 'wallet', title: 'Pencairan menunggu', perm: 'payout.manage', n: data.batches.length, empty: 'Tidak ada batch yang menunggu.',
			rows: data.batches.slice(0, 3).map((b) => ({ k: b.id, t: formatRupiah(b.amount), s: `Periode ${b.period}` })) },
		{ href: '/admin/verifikasi', icon: 'check', title: 'Verifikasi menunggu', perm: 'org.verify', n: data.kyc.length, empty: 'Semua pengajuan sudah diputuskan.',
			rows: data.kyc.slice(0, 3).map((k) => ({ k: k.id, t: k.name, s: `Diajukan ${formatShort(k.at)}` })) },
		{ href: '/admin/moderasi', icon: 'shield', title: 'Acara disembunyikan', perm: 'moderation.manage', n: data.hidden.length, empty: 'Tidak ada acara yang ditarik.',
			rows: data.hidden.slice(0, 3).map((e) => ({ k: e.id, t: e.title, s: e.reason })) }
	].filter((q) => can(data.me, q.perm)));
	const int = (x: number) => x.toLocaleString('id-ID');
</script>

<svelte:head><title>Dasbor admin — Golan Event</title></svelte:head>

<h1>Dasbor admin</h1>

{#if data.fin}
	<section class="card fin">
		<div class="fh">
			<div>
				<h2>30 hari terakhir</h2>
				<p class="muted">Dari pesanan yang sudah dibayar.</p>
			</div>
			<a class="btn soft" href="/admin/keuangan">Lihat keuangan</a>
		</div>
		<div class="fgrid">
			<dl class="nums">
				<div><dt>Pendapatan platform</dt><dd class="display">{formatRupiah(data.fin.fee)}</dd></div>
				<div><dt>Total transaksi</dt><dd>{formatRupiah(data.fin.gross)}</dd></div>
				<div><dt>Tiket terjual</dt><dd>{int(data.fin.tickets)} <small class="muted">dari {int(data.fin.orders)} pesanan</small></dd></div>
			</dl>
			<div class="chart">
				<h3>Transaksi 14 hari terakhir</h3>
				<Bars title="Total transaksi per hari" height={150} format={rupiahShort}
					data={data.fin.series.map((d) => { const t = new Date(`${d.date}T12:00:00+07:00`); return { label: `${t.getDate()}/${t.getMonth() + 1}`, value: d.gross, hint: t.toLocaleDateString('id-ID', { weekday: 'long', day: 'numeric', month: 'long' }) }; })} />
			</div>
		</div>
	</section>
{/if}

{#if queues.length}
	<h2 class="sec">Perlu tindakan</h2>
	<div class="queues">
		{#each queues as q (q.href)}
			<a class="card q" class:hot={q.n > 0} href={q.href}>
				<span class="qh"><span class="ic"><Icon name={q.icon} size={18} /></span><span class="ttl">{q.title}</span><strong class="display n">{q.n}</strong></span>
				{#if q.rows.length}
					<ul>
						{#each q.rows as r (r.k)}<li><span class="t">{r.t}</span><span class="s muted">{r.s}</span></li>{/each}
					</ul>
					{#if q.n > q.rows.length}<span class="more">dan {q.n - q.rows.length} lagi</span>{/if}
				{:else}
					<p class="muted ok"><Icon name="check" size={15} /> {q.empty}</p>
				{/if}
			</a>
		{/each}
	</div>
{:else if !data.fin}
	<p class="muted">Peran Anda belum punya izin untuk ringkasan ini. Pakai menu di samping.</p>
{/if}

{#if can(data.me, 'audit.read')}
	<section class="card">
		<div class="fh"><h2>Aktivitas terbaru</h2><a class="btn ghost" href="/admin/audit">Semua log</a></div>
		<ul class="log">
			{#each data.audit as e (e.at + e.action + e.targetId)}
				<li><span class="a">{e.action}</span><span class="by muted">{e.actorEmail || 'sistem'}</span><time class="muted" datetime={e.at}>{formatShort(e.at)}</time></li>
			{:else}
				<li class="muted">Belum ada catatan.</li>
			{/each}
		</ul>
	</section>
{/if}

<style>
	.fin { display: grid; gap: var(--space-3); }
	.fh { display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: var(--space-3); }
	.fh h2, .fh p { margin: 0; }
	.fgrid { display: grid; gap: var(--space-4); grid-template-columns: repeat(auto-fit, minmax(min(100%, 20rem), 1fr)); align-items: start; }
	.nums { margin: 0; display: grid; gap: var(--space-3); }
	.nums dt { font-size: var(--text-sm); color: var(--color-text-muted); font-weight: var(--weight-bold); }
	.nums dd { margin: 0; font-size: var(--text-xl, 1.5rem); font-weight: var(--weight-bold); font-variant-numeric: tabular-nums; }
	.nums .display { font-size: 2.25rem; line-height: 1.1; }
	.chart h3 { margin: 0 0 var(--space-2); font-size: var(--text-base); }
	.sec { margin: var(--space-5) 0 var(--space-3); font-size: var(--text-lg); }
	.queues { display: grid; gap: var(--space-4); grid-template-columns: repeat(auto-fit, minmax(min(100%, 17rem), 1fr)); margin-bottom: var(--space-4); }
	.q { margin: 0; display: grid; gap: var(--space-2); align-content: start; color: inherit; text-decoration: none; transition: translate var(--duration-base) var(--ease-out); }
	.q:hover { translate: 0 -3px; }
	.q.hot { background: var(--color-primary-soft); }
	.qh { display: flex; align-items: center; gap: var(--space-2); }
	.ic { width: 34px; height: 34px; display: grid; place-items: center; border-radius: 10px; background: var(--kuning); color: var(--tinta); flex: none; }
	.ttl { flex: 1; font-weight: var(--weight-bold); }
	.n { font-size: 1.75rem; line-height: 1; }
	.q ul { list-style: none; margin: 0; padding: 0; display: grid; gap: var(--space-2); }
	.q li { display: grid; min-width: 0; }
	.q .t { font-weight: var(--weight-bold); overflow-wrap: anywhere; }
	.q .s { font-size: var(--text-xs); overflow-wrap: anywhere; }
	.more { font-size: var(--text-sm); color: var(--color-text-muted); }
	.ok { margin: 0; display: flex; align-items: center; gap: var(--space-1); font-size: var(--text-sm); }
	.log { list-style: none; margin: var(--space-2) 0 0; padding: 0; display: grid; }
	.log li { display: grid; grid-template-columns: minmax(0, 1.2fr) minmax(0, 1fr) auto; gap: var(--space-3); padding: var(--space-2) 0; border-top: 1px solid var(--color-border); font-size: var(--text-sm); }
	.log .a { font-weight: var(--weight-bold); overflow-wrap: anywhere; }
	.log .by { overflow-wrap: anywhere; }
	@media (max-width: 600px) { .log li { grid-template-columns: 1fr auto; } .log .by { grid-column: 1; grid-row: 2; } }
</style>
