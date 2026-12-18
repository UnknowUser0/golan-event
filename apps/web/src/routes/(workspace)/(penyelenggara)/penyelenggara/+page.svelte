<script lang="ts">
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
				<h2>{o.name}</h2>
				<span class="badge">{roleName[o.role ?? ''] ?? ''}</span>
				<span class="badge {kyc[o.kycStatus]?.[1] ?? ''}">{kyc[o.kycStatus]?.[0] ?? ''}</span>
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
	.org { color: inherit; text-decoration: none; }
	.grid { display: grid; gap: var(--space-4); grid-template-columns: repeat(auto-fit, minmax(260px, 1fr)); }
	.head { justify-content: space-between; margin-bottom: var(--space-4); }
</style>
