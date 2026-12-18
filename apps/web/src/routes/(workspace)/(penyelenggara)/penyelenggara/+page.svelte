<script lang="ts">
	import Icon from '@golan/ui/Icon.svelte';
	import { topicLabel } from '#lib/topics.ts';
	let { data } = $props();
	const kyc: Record<string, [string, string]> = {
		KYC_STATUS_NOT_SUBMITTED: ['Belum diajukan', 'urgent'],
		KYC_STATUS_PENDING: ['Menunggu verifikasi', ''],
		KYC_STATUS_APPROVED: ['Terverifikasi', 'good'],
		KYC_STATUS_REJECTED: ['Ditolak', 'urgent']
	};
	const roleName: Record<string, string> = { ROLE_OWNER: 'Pemilik', ROLE_STAFF_CHECKIN: 'Staf check-in', ROLE_FINANCE: 'Keuangan' };
</script>

<svelte:head><title>Penyelenggara — Golan Event</title></svelte:head>

<div class="row head"><h1>Organisasi Anda</h1><a class="btn" href="/penyelenggara/baru">Buat organisasi</a></div>
{#if data.orgs.length}
	<div class="grid">
		{#each data.orgs as o (o.id)}
			<a class="card org" href="/penyelenggara/{o.id}">
				<span class="ban" style:background-image={o.banner ? `url("${o.banner}")` : undefined}></span>
				<span class="lg">{#if o.logo}<img src={o.logo} alt="" width="56" height="56" />{:else}<Icon name="building" size={24} />{/if}</span>
				<h2>{o.name}</h2>
				<span class="tags"><span class="badge">{roleName[o.role ?? ''] ?? ''}</span><span class="badge {kyc[o.kycStatus]?.[1] ?? ''}">{kyc[o.kycStatus]?.[0] ?? ''}</span></span>
				<span class="tags tp">{#each o.topics ?? [] as t (t)}<span class="chip">{topicLabel(t)}</span>{/each}</span>
			</a>
		{/each}
	</div>
{:else}
	<section class="card">
		<h2>Mau membuat acara?</h2>
		<p class="muted">Daftarkan organisasi Anda lebih dulu. Setelah admin memverifikasinya, Anda bisa membuat acara dan menjual tiket.</p>
		<a class="btn" href="/penyelenggara/baru">Buat organisasi</a>
	</section>
{/if}

<style>
	.org { color: inherit; text-decoration: none; padding: 0; overflow: hidden; display: grid; transition: translate var(--duration-base) var(--ease-out); }
	.org:hover { translate: 0 -3px; }
	.ban { height: 90px; background: linear-gradient(120deg, var(--biru), var(--merah-muda) 60%, var(--kuning)); background-size: cover; background-position: center; }
	.lg { width: 56px; height: 56px; margin: -28px 0 0 var(--space-4); border-radius: 16px; border: 3px solid var(--color-surface); background: var(--kuning); color: var(--tinta); display: grid; place-items: center; overflow: hidden; }
	.lg img { width: 100%; height: 100%; object-fit: cover; }
	.org h2 { margin: var(--space-2) var(--space-4) 0; font-size: var(--text-lg); }
	.tags { display: flex; gap: var(--space-2); flex-wrap: wrap; padding: var(--space-2) var(--space-4) var(--space-4); }
	.tp { padding-top: 0; }
	.chip { font-size: var(--text-xs); color: var(--color-text-muted); border: 1px solid var(--color-border); border-radius: 999px; padding: 2px var(--space-3); }
	.grid { display: grid; gap: var(--space-4); grid-template-columns: repeat(auto-fit, minmax(260px, 1fr)); }
	.head { justify-content: space-between; }
</style>
