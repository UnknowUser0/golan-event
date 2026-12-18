<script lang="ts">
	import Select from '@golan/ui/Select.svelte';
	import Icon from '@golan/ui/Icon.svelte';
	import { formatShort } from '@golan/ui/format';
	let { data } = $props();
	let q = $state('');
	let only = $state<'' | 'in' | 'out'>('');
	const total = $derived(data.people.length);
	const inside = $derived(data.people.filter((p) => p.checkedInAt).length);
	const rows = $derived(
		data.people.filter((p) => {
			if (only === 'in' && !p.checkedInAt) return false;
			if (only === 'out' && p.checkedInAt) return false;
			const s = q.trim().toLowerCase();
			return !s || p.holderName.toLowerCase().includes(s) || p.code.toLowerCase().includes(s);
		})
	);
</script>

<svelte:head><title>Peserta — {data.ev.title}</title></svelte:head>

<a class="back" href="/penyelenggara/{data.ev.organizationId}/acara/{data.ev.id}"><Icon name="arrow-left" size={16} /> {data.ev.title}</a>
<h1>Peserta</h1>

<div class="stats">
	<div class="card"><span class="muted">Pemegang tiket</span><strong class="display">{total.toLocaleString('id-ID')}</strong></div>
	<div class="card"><span class="muted">Sudah masuk</span><strong class="display">{inside.toLocaleString('id-ID')}</strong></div>
	<div class="card"><span class="muted">Belum hadir</span><strong class="display">{(total - inside).toLocaleString('id-ID')}</strong></div>
</div>
<div class="meter" role="progressbar" aria-label="Peserta yang sudah masuk" aria-valuemin="0" aria-valuemax={total} aria-valuenow={inside}><span style="transform: scaleX({inside / Math.max(1, total)})"></span></div>

<form class="filters" role="search" onsubmit={(e) => e.preventDefault()}>
	<label class="sr-only" for="cari">Cari nama atau kode</label>
	<div class="s"><Icon name="search" size={18} /><input id="cari" type="search" bind:value={q} maxlength="80" placeholder="Cari nama atau kode tiket" autocomplete="off" /></div>
	<Select label="Status check-in" bind:value={only} options={[{ value: '', label: 'Semua' }, { value: 'in', label: 'Sudah masuk' }, { value: 'out', label: 'Belum hadir' }]} />
</form>

{#if rows.length}
	<div class="card tablewrap">
		<table>
			<thead><tr><th>Nama</th><th>Tiket</th><th>Kode</th><th>Check-in</th></tr></thead>
			<tbody>
				{#each rows as p (p.ticketId)}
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
{:else}
	<div class="card empty"><Icon name="users" size={32} /><p>{total ? 'Tidak ada yang cocok dengan pencarianmu.' : 'Belum ada tiket terjual.'}</p></div>
{/if}

<style>
	.stats { display: grid; gap: var(--space-3); grid-template-columns: repeat(auto-fit, minmax(160px, 1fr)); margin-block: var(--space-4); }
	.stats .card { display: grid; gap: 2px; }
	.stats strong { font-size: var(--text-xl); }
	.filters { display: flex; gap: var(--space-3); margin-block: var(--space-4); flex-wrap: wrap; }
	.s { position: relative; flex: 1; min-width: 14rem; }
	.s :global(.ico) { position: absolute; left: 16px; top: 15px; color: var(--color-text-muted); }
	.s input { padding-left: 44px; border-radius: var(--radius-pill); }
	.tablewrap { overflow-x: auto; padding: var(--space-2); }
	.mono { font-family: ui-monospace, monospace; font-size: var(--text-xs); }
	.empty { display: grid; place-items: center; gap: var(--space-3); padding: var(--space-12); text-align: center; color: var(--color-text-muted); }
</style>
