<script lang="ts">
	import { page } from '$app/state';
	import Icon from '@golan/ui/Icon.svelte';
	import { topicLabel } from '#lib/topics.ts';
	let { data, children } = $props();
	const b = $derived(data.orgBase);
	const approved = $derived(b.org.kycStatus === 'KYC_STATUS_APPROVED');
	const types: Record<string, string> = { individual: 'Perorangan', community: 'Komunitas', foundation: 'Yayasan', cv: 'CV', pt: 'PT', other: 'Organisasi' };
	const kyc: Record<string, [string, string]> = {
		KYC_STATUS_NOT_SUBMITTED: ['Belum diajukan', 'urgent'],
		KYC_STATUS_PENDING: ['Menunggu verifikasi', ''],
		KYC_STATUS_APPROVED: ['Terverifikasi', 'good'],
		KYC_STATUS_REJECTED: ['Verifikasi ditolak', 'urgent']
	};
	const k = $derived(kyc[b.org.kycStatus] ?? ['', '']);
	const base = $derived(`/penyelenggara/${page.params.org}`);
	// The big header is for the overview; the other pages are working screens.
	const hero = $derived(page.url.pathname === base);
</script>

{#if hero}
	<header class="hero card" aria-label="Profil organisasi">
		<div class="banner" style:background-image={b.banner ? `url("${b.banner}")` : undefined}></div>
		<div class="who">
			<span class="logo">{#if b.logo}<img src={b.logo} alt="" width="84" height="84" />{:else}<Icon name="building" size={34} />{/if}</span>
			<div class="txt">
				<h1>{b.org.name}</h1>
				<p class="meta"><span class="badge">{types[b.org.orgType ?? ''] ?? 'Organisasi'}</span><span class="badge {k[1]}">{k[0]}</span>{#if b.org.city}<span class="muted">{b.org.city}, {b.org.country}</span>{/if}</p>
				{#if b.org.topics?.length}<p class="meta tp">{#each b.org.topics as t (t)}<span class="badge">{topicLabel(t)}</span>{/each}</p>{/if}
			</div>
			{#if approved}<a class="btn soft sm pub" href="/o/{b.org.id}">Lihat halaman publik</a>{/if}
		</div>
	</header>
{/if}
{@render children()}

<style>
	.hero { padding: 0; overflow: hidden; }
	.banner { height: 150px; background: linear-gradient(120deg, var(--biru), var(--merah-muda) 60%, var(--kuning)); background-size: cover; background-position: center; }
	.who { display: flex; align-items: flex-end; gap: var(--space-4); flex-wrap: wrap; padding: 0 var(--space-6) var(--space-4); }
	.logo { width: 84px; height: 84px; margin-top: -42px; border-radius: 24px; border: 4px solid var(--color-surface); background: var(--kuning); color: var(--tinta); display: grid; place-items: center; overflow: hidden; flex: none; }
	.logo img { width: 100%; height: 100%; object-fit: cover; }
	.txt { flex: 1; min-width: 200px; padding-top: var(--space-3); }
	h1 { font-size: 1.6rem; margin: 0; }
	.meta { display: flex; flex-wrap: wrap; align-items: center; gap: var(--space-2); margin: var(--space-1) 0 0; }
	.pub { align-self: center; }
</style>
