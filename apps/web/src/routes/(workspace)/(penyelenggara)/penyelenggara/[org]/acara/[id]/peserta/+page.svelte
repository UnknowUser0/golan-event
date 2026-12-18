<script lang="ts">
	import Select from '@golan/ui/Select.svelte';
	import Icon from '@golan/ui/Icon.svelte';
	import Pager from '@golan/ui/Pager.svelte';
	import { formatShort } from '@golan/ui/format';
	let { data } = $props();
	// Filtering and paging happen on the server (a big event has thousands of ticket holders):
	// the form below is a plain GET, so every state is a shareable link.
	// svelte-ignore state_referenced_locally
	let status = $state(data.status);
	let form = $state<HTMLFormElement>();
	const link = (t: string) => `?${new URLSearchParams({ ...(data.q ? { q: data.q } : {}), ...(data.status ? { status: data.status } : {}), halaman: t })}`;
</script>

<svelte:head><title>Peserta — {data.ev.title}</title></svelte:head>

<a class="back" href="/penyelenggara/{data.ev.organizationId}/acara/{data.ev.id}"><Icon name="arrow-left" size={16} /> {data.ev.title}</a>
<h1>Peserta</h1>

<div class="stats">
	<div class="card"><span class="muted">Pemegang tiket</span><strong class="display">{data.total.toLocaleString('id-ID')}</strong></div>
	<div class="card"><span class="muted">Sudah masuk</span><strong class="display">{data.inside.toLocaleString('id-ID')}</strong></div>
	<div class="card"><span class="muted">Belum hadir</span><strong class="display">{(data.total - data.inside).toLocaleString('id-ID')}</strong></div>
</div>
<div class="meter" role="progressbar" aria-label="Peserta yang sudah masuk" aria-valuemin="0" aria-valuemax={data.total} aria-valuenow={data.inside}><span style="transform: scaleX({data.inside / Math.max(1, data.total)})"></span></div>

<form class="filters" role="search" method="GET" bind:this={form}>
	<label class="sr-only" for="cari">Cari nama atau kode</label>
	<div class="s"><Icon name="search" size={18} /><input id="cari" name="q" type="search" value={data.q} maxlength="80" placeholder="Cari nama atau kode tiket" autocomplete="off" /></div>
	<div class="st"><Select name="status" label="Status check-in" bind:value={status} onchange={() => setTimeout(() => form?.requestSubmit())} options={[{ value: '', label: 'Semua' }, { value: 'in', label: 'Sudah masuk' }, { value: 'out', label: 'Belum hadir' }]} /></div>
	<button class="btn soft">Cari</button>
	<a class="btn ghost" href="peserta/csv" download>Unduh CSV</a>
</form>

{#if data.people.length}
	<div class="card tablewrap">
		<table>
			<thead><tr><th>Nama</th><th>Tiket</th><th>Kode</th><th>Check-in</th></tr></thead>
			<tbody>
				{#each data.people as p (p.ticketId)}
					<tr>
						<td>{p.holderName}</td>
						<td>{p.tierName}</td>
						<td class="mono">{p.code}</td>
						<td>{#if p.checkedInAt}<span class="badge ok"><Icon name="check" size={12} /> {formatShort(p.checkedInAt, data.ev.timezone)}</span>{:else}<span class="muted">Belum</span>{/if}</td>
					</tr>
				{/each}
			</tbody>
		</table>
	</div>
	<Pager next={data.next} nextHref={link} firstHref={data.first ? `?${new URLSearchParams({ ...(data.q ? { q: data.q } : {}), ...(data.status ? { status: data.status } : {}) })}` : undefined} label="Halaman peserta" />
{:else}
	<div class="card empty"><Icon name="users" size={32} /><p>{data.total ? 'Tidak ada yang cocok dengan pencarianmu.' : 'Belum ada tiket terjual.'}</p></div>
{/if}

<style>
	.stats { display: grid; gap: var(--space-3); grid-template-columns: repeat(3, minmax(0, 1fr)); margin-block: var(--space-4); }
	.stats .card { display: grid; gap: 2px; }
	.stats strong { font-size: var(--text-xl); }
	.filters { display: flex; gap: var(--space-3); margin-block: var(--space-4); flex-wrap: wrap; }
	.s { position: relative; flex: 3 1 14rem; }
	.st { flex: 1 1 12rem; }
	.filters .btn { flex: none; }
	.filters { align-items: center; }
	.s :global(.ico) { position: absolute; left: 16px; top: 15px; color: var(--color-text-muted); }
	.s input { padding-left: 44px; border-radius: var(--radius-pill); }
	.tablewrap { overflow-x: auto; padding: var(--space-2); }
	.mono { font-family: ui-monospace, monospace; font-size: var(--text-xs); }
	.empty { display: grid; place-items: center; gap: var(--space-3); padding: var(--space-12); text-align: center; color: var(--color-text-muted); }
</style>
