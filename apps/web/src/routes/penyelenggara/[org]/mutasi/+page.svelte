<script lang="ts">
	import Icon from '@golan/ui/Icon.svelte';
	import { formatRupiah, formatShort } from '@golan/ui/format';
	let { data } = $props();
	// Ledger kinds are internal names; show them readable and fall back to the raw name.
	const kind = (k: string) => k.replace(/[_.]+/g, ' ').toLowerCase().replace(/^\w/, (c) => c.toUpperCase());
</script>

<svelte:head><title>Mutasi — {data.org.name}</title></svelte:head>

<h1>Mutasi saldo</h1>
<p class="muted">Setiap uang masuk dan keluar dari saldo {data.org.name}. Plus menambah saldo, minus mengurangi.</p>

{#if data.entries.length}
	<div class="card tablewrap">
		<table>
			<thead><tr><th>Waktu</th><th>Jenis</th><th>Referensi</th><th class="r">Jumlah</th></tr></thead>
			<tbody>
				{#each data.entries as e (e.transactionId + e.account)}
					{@const n = Number(e.amount?.idr ?? 0)}
					<tr>
						<td>{formatShort(e.createdAt)}</td>
						<td>{kind(e.kind)}</td>
						<td class="mono">{e.reference}</td>
						<td class="r amt" class:neg={n < 0}>{n < 0 ? '−' : '+'} {formatRupiah(Math.abs(n))}</td>
					</tr>
				{/each}
			</tbody>
		</table>
	</div>
	{#if data.next}<p><a class="btn soft" href="?halaman={encodeURIComponent(data.next)}">Lebih lama <Icon name="arrow-right" size={18} /></a></p>{/if}
{:else}
	<div class="card empty"><Icon name="wallet" size={32} /><p>Belum ada mutasi. Penjualan pertama akan muncul di sini.</p></div>
{/if}

<style>
	.tablewrap { overflow-x: auto; padding: var(--space-2); margin-block: var(--space-4); }
	.r { text-align: right; white-space: nowrap; }
	.mono { font-family: ui-monospace, monospace; font-size: var(--text-xs); word-break: break-all; }
	.amt { font-weight: var(--weight-extrabold); color: var(--color-ok-text); }
	.amt.neg { color: var(--color-urgent-text); }
	.empty { display: grid; place-items: center; gap: var(--space-3); padding: var(--space-12); text-align: center; color: var(--color-text-muted); }
</style>
