<script lang="ts">
	import { enhance } from '$app/forms';
	import { formatShort } from '@golan/ui/format';
	let { data, form } = $props();
	const types: Record<string, string> = { individual: 'Perorangan', community: 'Komunitas', foundation: 'Yayasan', cv: 'CV', pt: 'PT', other: 'Lainnya' };
</script>

<svelte:head><title>Admin — Golan Event</title></svelte:head>

<h1>Admin platform</h1>
{#if form?.error}<p class="alert error" role="alert">{form.error}</p>{/if}

<section class="card">
	<h2>Verifikasi menunggu ({data.kyc.length})</h2>
	{#each data.kyc as k (k.organizationId)}
		<div class="kyc">
			<p><strong>{k.organizationName}</strong> · {types[k.organization?.orgType ?? ''] ?? ''} · diajukan {formatShort(k.submittedAt)}</p>
			{#if k.organization}
				{@const o = k.organization}
				<dl class="facts">
					<dt>Nama sesuai dokumen</dt><dd>{k.legalName}</dd>
					<dt>Alamat</dt><dd>{o.address}, {o.city}, {o.country} {o.postalCode}</dd>
					<dt>Kontak</dt><dd>{o.contactEmail} · {o.contactPhone}</dd>
					<dt>Penanggung jawab</dt><dd>{o.picName}</dd>
				</dl>
			{/if}
			{#if data.docs[k.documentMediaId]?.download}
				<a href={data.docs[k.documentMediaId].download} target="_blank" rel="noopener noreferrer">Buka dokumen</a>
			{/if}
			<form method="POST" action="?/review" use:enhance class="row">
				<input type="hidden" name="org" value={k.organizationId} />
				<label class="sr-only" for="note-{k.organizationId}">Catatan</label>
				<input id="note-{k.organizationId}" name="note" placeholder="Catatan (wajib jika ditolak)" />
				<button class="btn" name="approve" value="true">Setujui</button>
				<button class="btn danger" name="approve" value="false">Tolak</button>
			</form>
		</div>
	{:else}
		<p class="muted">Tidak ada pengajuan.</p>
	{/each}
</section>

<section class="card">
	<h2>Pengguna</h2>
	<form method="GET" class="row">
		<label class="sr-only" for="q">Cari</label>
		<input id="q" name="q" placeholder="Cari email atau nama" value={data.q} />
		<button class="btn soft">Cari</button>
	</form>
	<table>
		<thead><tr><th>Nama</th><th>Email</th><th>Peran</th></tr></thead>
		<tbody>
			{#each data.users as u (u.id)}
				<tr><td>{u.name}</td><td>{u.email}</td><td>{u.roles?.join(', ')}</td></tr>
			{/each}
		</tbody>
	</table>
</section>

<style>
	section { margin-top: var(--space-4); }
	.kyc { border-top: 1px solid var(--color-border); padding-block: var(--space-3); }
	.facts { display: grid; grid-template-columns: max-content 1fr; gap: var(--space-1) var(--space-4); margin: var(--space-2) 0; }
	.facts dt { color: var(--color-muted, inherit); }
	.facts dd { margin: 0; }
	.kyc form input { flex: 1; min-width: 200px; }
</style>
