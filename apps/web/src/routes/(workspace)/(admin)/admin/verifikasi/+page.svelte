<script lang="ts">
	import { enhance } from '$app/forms';
	import { confirmDialog } from '@golan/ui/confirm';
	import Icon from '@golan/ui/Icon.svelte';
	import Pager from '@golan/ui/Pager.svelte';
	import { formatShort } from '@golan/ui/format';
	let { data } = $props();
	// The queue can grow long: show 6 cards at a time (the list is loaded whole, so this pages in the browser).
	const SIZE = 6;
	let page = $state(1);
	const pages = $derived(Math.max(1, Math.ceil(data.kyc.length / SIZE)));
	const shown = $derived(data.kyc.slice((Math.min(page, pages) - 1) * SIZE, Math.min(page, pages) * SIZE));
	const types: Record<string, string> = { individual: 'Perorangan', community: 'Komunitas', foundation: 'Yayasan', cv: 'CV', pt: 'PT', other: 'Lainnya' };
	const pic = (id: string | undefined, size: string) => (id ? (data.pics[id]?.[size] ?? data.pics[id]?.original ?? '') : '');
	let busy = $state('');
</script>

<svelte:head><title>Verifikasi — Admin Golan Event</title></svelte:head>

<h1>Verifikasi</h1>
<p class="muted">Periksa dokumen dan tampilan organisasi sebelum disetujui. Organisasi yang belum terverifikasi tidak bisa menjual tiket berbayar.</p>

<h2>Menunggu ({data.kyc.length})</h2>
{#if data.kyc.length}
	<ul class="grid">
		{#each shown as k (k.organizationId)}
			{@const o = k.organization}
			<li class="card kyc">
				<div class="ban" style:background-image={pic(o?.bannerMediaId, 'card') ? `url(${pic(o?.bannerMediaId, 'card')})` : undefined}></div>
				<div class="head">
					<span class="logo">{#if pic(o?.logoMediaId, 'thumb')}<img src={pic(o?.logoMediaId, 'thumb')} alt="" />{:else}<Icon name="building" size={26} />{/if}</span>
					<div class="who">
						<strong>{k.organizationName}</strong>
						<span class="muted">{types[o?.orgType ?? ''] ?? ''} · diajukan {formatShort(k.submittedAt)}</span>
					</div>
				</div>
				{#if o}
					{#if o.description}<p class="desc">{o.description}</p>{/if}
					<dl class="facts">
						<dt>Nama sesuai dokumen</dt><dd>{k.legalName}</dd>
						<dt>Alamat</dt><dd>{o.address}, {o.city}, {o.country} {o.postalCode}</dd>
						<dt>Kontak</dt><dd>{o.contactEmail}<br />{o.contactPhone}</dd>
						<dt>Penanggung jawab</dt><dd>{o.picName}</dd>
					</dl>
				{/if}
				{#if data.docs[k.documentMediaId]?.download}
					<a class="doc" href={data.docs[k.documentMediaId].download} target="_blank" rel="noopener noreferrer"><Icon name="file" size={16} /> Buka dokumen</a>
				{/if}
				<form method="POST" action="?/review" class="rv"
					use:enhance={async ({ cancel, submitter }) => {
						const approve = (submitter as HTMLButtonElement | null)?.value === 'true';
						if (!(await confirmDialog(approve ? `Setujui “${k.organizationName}”?` : `Tolak “${k.organizationName}”?`))) return cancel();
						busy = k.organizationId;
						return async ({ update }) => { await update(); busy = ''; };
					}}>
					<input type="hidden" name="org" value={k.organizationId} />
					<label class="sr-only" for="note-{k.organizationId}">Catatan</label>
					<input id="note-{k.organizationId}" name="note" maxlength="500" placeholder="Catatan (wajib jika ditolak)" />
					<div class="acts">
						<button class="btn" name="approve" value="true" disabled={busy === k.organizationId}>Setujui</button>
						<button class="btn danger" name="approve" value="false" disabled={busy === k.organizationId}>Tolak</button>
					</div>
				</form>
			</li>
		{/each}
	</ul>
	<Pager {page} {pages} onpage={(p) => (page = p)} total={data.kyc.length} label="Halaman pengajuan" />
{:else}
	<div class="card empty"><Icon name="check" size={32} /><p class="muted">Tidak ada pengajuan yang menunggu.</p></div>
{/if}

<style>
	.grid { list-style: none; margin: 0 0 var(--space-3); padding: 0; display: grid; grid-template-columns: repeat(auto-fill, minmax(min(100%, 22rem), 1fr)); gap: var(--space-4); }
	.kyc { margin: 0; padding: 0 0 var(--space-3); display: grid; gap: var(--space-2); align-content: start; overflow: hidden; }
	.kyc > :not(.ban) { margin-inline: var(--space-4); }
	.ban { height: 96px; background: var(--color-blue, #1538d6) center / cover; }
	.head { display: grid; gap: var(--space-2); margin-top: -28px; }
	.logo { flex: none; width: 56px; height: 56px; border-radius: 14px; display: grid; place-items: center; overflow: hidden; background: var(--color-surface); border: 3px solid var(--color-surface); box-shadow: 0 0 0 1px var(--color-border); color: var(--color-text-muted); }
	.logo img { width: 100%; height: 100%; object-fit: cover; }
	.who { display: grid; min-width: 0; }
	.who strong { overflow-wrap: anywhere; }
	.who span { font-size: var(--text-sm); }
	.desc { margin: 0; color: var(--color-text-muted); font-size: var(--text-sm); display: -webkit-box; -webkit-line-clamp: 2; line-clamp: 2; -webkit-box-orient: vertical; overflow: hidden; }
	.facts { display: grid; grid-template-columns: max-content 1fr; gap: 2px var(--space-3); margin: 0; font-size: var(--text-sm); }
	.facts dt { color: var(--color-text-muted); }
	.facts dd { margin: 0; overflow-wrap: anywhere; }
	.doc { display: inline-flex; align-items: center; gap: var(--space-1); justify-self: start; font-weight: var(--weight-bold); }
	.rv { display: grid; gap: var(--space-2); border-top: 2px dashed var(--color-border); padding-top: var(--space-3); }
	.acts { display: flex; gap: var(--space-2); }
	.acts .btn { flex: 1; }
	.empty { display: grid; justify-items: center; gap: var(--space-2); padding: var(--space-8) var(--space-4); color: var(--color-text-muted); text-align: center; }
	.empty p { margin: 0; }
</style>
