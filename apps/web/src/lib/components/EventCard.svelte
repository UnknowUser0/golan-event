<script lang="ts">
	import { formatShort, lowestPrice } from '#lib/format.ts';
	import type { GolanEvent } from '#lib/types.ts';
	let { event, cover }: { event: GolanEvent; cover?: string } = $props();
</script>

<a class="card ev" href="/acara/{event.slug}">
	{#if cover}
		<img src={cover} alt="" width="800" height="450" loading="lazy" />
	{:else}
		<div class="ph" aria-hidden="true"></div>
	{/if}
	<div class="body">
		<p class="muted when">{formatShort(event.startsAt, event.timezone)} · {event.venue?.city || 'Online'}</p>
		<h2>{event.title}</h2>
		{#if event.tiers?.length}<span class="badge">{lowestPrice(event.tiers)}</span>{/if}
	</div>
</a>

<style>
	.ev { display: block; padding: 0; overflow: hidden; color: inherit; text-decoration: none; }
	img, .ph { aspect-ratio: 16 / 9; width: 100%; object-fit: cover; background: var(--color-primary-soft); }
	.body { padding: var(--space-4); }
	.when { font-size: var(--text-xs); margin-bottom: var(--space-1); }
	h2 { font-size: var(--text-base); }
</style>
