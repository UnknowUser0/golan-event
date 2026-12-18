<script lang="ts">
	import Select from '@golan/ui/Select.svelte';
	import Pager from '@golan/ui/Pager.svelte';
	let { data } = $props();
	const when = (iso: string) =>
		new Intl.DateTimeFormat('id-ID', { dateStyle: 'medium', timeStyle: 'short', timeZone: 'Asia/Jakarta' }).format(new Date(iso));
	const detail = (json: string) => (json && json !== '{}' ? json : '');
</script>

<svelte:head><title>Log audit — Admin Golan Event</title></svelte:head>

<h1>Log audit</h1>
<p class="muted">Semua tindakan admin dan keuangan dari setiap layanan, terbaru di atas. Catatan ini tidak bisa diubah.</p>

<form method="GET" class="row filters">
	<div>
		<label for="service">Layanan</label>
		<Select id="service" name="service" value={data.service ?? ''} options={[{ value: '', label: 'Semua' }, ...data.services.map((s) => ({ value: s, label: s }))]} />
	</div>
	<div class="grow"><label for="target">ID sasaran</label><input id="target" name="target" value={data.target} placeholder="ID organisasi, acara, batch…" /></div>
	<button class="btn soft">Saring</button>
</form>

<div class="card scroll">
	<table>
		<thead><tr><th>Waktu (WIB)</th><th>Pelaku</th><th>Tindakan</th><th>Sasaran</th><th>Rincian</th></tr></thead>
		<tbody>
			{#each data.entries as e (e.id)}
				<tr>
					<td>{when(e.at)}</td>
					<td>{e.actorEmail || e.actorId}</td>
					<td><code>{e.action}</code><br /><span class="hint">{e.service}</span></td>
					<td>{e.targetType}<br /><a class="hint" href="?{new URLSearchParams({ target: e.targetId })}">{e.targetId}</a></td>
					<td><code class="detail">{detail(e.detailJson)}</code></td>
				</tr>
			{:else}
				<tr><td colspan="5" class="muted">Belum ada catatan.</td></tr>
			{/each}
		</tbody>
	</table>
</div>
<Pager next={data.next} nextHref={(t) => `?${new URLSearchParams({ service: data.service, target: data.target, page: t })}`} firstHref={data.page ? `?${new URLSearchParams({ service: data.service, target: data.target })}` : undefined} label="Halaman log" />

<style>
	.filters { align-items: end; }
	.filters .grow { flex: 1; min-width: 220px; }
	.scroll { overflow-x: auto; }
	.detail { white-space: pre-wrap; word-break: break-word; font-size: var(--text-xs); }
</style>
