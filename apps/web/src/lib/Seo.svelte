<script lang="ts">
	import { page } from '$app/state';
	import { jsonLdScript } from './jsonld.ts';
	// Title, description, canonical, Open Graph, Twitter card and optional JSON-LD for one page.
	// `image` may be a path; it is made absolute because link previews need a full URL.
	let { title, description, image, path = page.url.pathname, type = 'website', jsonLd = [], noindex = false }: {
		noindex?: boolean; title: string; description: string; image?: string; path?: string; type?: string; jsonLd?: unknown[];
	} = $props();
	const origin = $derived(page.url.origin);
	const url = $derived(origin + path);
	const img = $derived(image ? (image.startsWith('http') ? image : origin + image) : '');
</script>

<svelte:head>
	<title>{title}</title>
	<meta name="description" content={description} />
	{#if noindex}<meta name="robots" content="noindex" />{/if}
	<link rel="canonical" href={url} />
	<meta property="og:site_name" content="Golan Event" />
	<meta property="og:locale" content="id_ID" />
	<meta property="og:type" content={type} />
	<meta property="og:title" content={title} />
	<meta property="og:description" content={description} />
	<meta property="og:url" content={url} />
	{#if img}<meta property="og:image" content={img} />{/if}
	<meta name="twitter:card" content={img ? 'summary_large_image' : 'summary'} />
	<meta name="twitter:title" content={title} />
	<meta name="twitter:description" content={description} />
	{#if img}<meta name="twitter:image" content={img} />{/if}
	{#each jsonLd as d}{@html jsonLdScript(d)}{/each}
</svelte:head>
