<script lang="ts">
	import EventCard from '@golan/ui/EventCard.svelte';
	import Icon from '@golan/ui/Icon.svelte';
	import Logo from '@golan/ui/Logo.svelte';
	import { reveal } from '@golan/ui/motion';
	let { data } = $props();
	const org = $derived(data.org);
</script>

<svelte:head>
	<title>{org.name} — Golan Event</title>
	<meta name="description" content={org.description} />
</svelte:head>

<header class="hero-block top" class:pic={data.banner} style:background-image={data.banner ? `linear-gradient(180deg, rgb(14 19 48 / 0.15), rgb(14 19 48 / 0.75)), url("${data.banner}")` : undefined}>
	<div class="art" aria-hidden="true"><Logo size={260} word={false} /></div>
	<div class="who">
		{#if data.logo}<img class="logo" src={data.logo} alt="" width="96" height="96" />{:else}<span class="logo ph" aria-hidden="true"><Icon name="building" size={40} /></span>{/if}
		<div>
			<p class="chip verified" class:on={org.kycStatus === 'KYC_STATUS_APPROVED'}>
				<Icon name={org.kycStatus === 'KYC_STATUS_APPROVED' ? 'shield' : 'building'} size={14} />
				{org.kycStatus === 'KYC_STATUS_APPROVED' ? 'Penyelenggara terverifikasi' : 'Penyelenggara'}
			</p>
			<h1>{org.name}</h1>
			{#if org.foundedOn}<p class="muted">Berdiri sejak {new Intl.DateTimeFormat('id-ID', { dateStyle: 'long' }).format(new Date(org.foundedOn + 'T00:00:00'))}</p>{/if}
			{#if org.description}<p class="muted desc">{org.description}</p>{/if}
		</div>
	</div>
</header>

<section class="sec" aria-labelledby="acara">
	<h2 id="acara">Acara dari {org.name}</h2>
	{#if data.hits.length}
		<div class="grid">
			{#each data.hits as h, i (h.id)}
				<div use:reveal={{ delay: (i % 3) * 80 }}><EventCard event={h} cover={data.covers[h.coverMediaId]?.card} /></div>
			{/each}
		</div>
	{:else}
		<div class="card empty"><Icon name="calendar" size={32} /><p>Belum ada acara yang tayang.</p></div>
	{/if}
</section>

<style>
	.top { margin-block: var(--space-2) var(--space-8); padding: var(--space-8) var(--space-6); min-height: 220px; display: flex; align-items: flex-end; isolation: isolate; border-radius: 32px; }
	.top.pic { background-size: cover; background-position: center; }
	.top.pic .art { display: none; }
	.art { position: absolute; right: -70px; top: -60px; color: #fff; z-index: -1; opacity: 0.9; }
	.who { display: flex; gap: var(--space-4); align-items: flex-end; flex-wrap: wrap; }
	.logo { width: 96px; height: 96px; border-radius: 28px; object-fit: cover; background: var(--color-surface); flex: none; }
	.ph { display: grid; place-items: center; color: var(--tinta); background: var(--kuning); }
	h1 { color: #fff; font-size: clamp(1.8rem, 5vw, 3rem); margin: var(--space-2) 0; }
	.desc { max-width: 42rem; margin: 0; }
	.verified { background: rgb(255 255 255 / 0.14); border-color: rgb(255 255 255 / 0.3); color: #fff; }
	.verified.on { background: var(--kuning); color: var(--tinta); border: 0; }
	.sec { margin-block: var(--space-8); }
	.empty { display: grid; place-items: center; gap: var(--space-3); padding: var(--space-12); text-align: center; color: var(--color-text-muted); }
</style>
