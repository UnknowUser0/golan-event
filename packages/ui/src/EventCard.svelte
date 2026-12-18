<script lang="ts">
	import { formatShort, lowestPrice, formatPrice } from '@golan/ui/format';
	import type { EventHit, GolanEvent } from '@golan/ui/types';
	import { placeholderCover } from './images';
	import Icon from './Icon.svelte';
	// Takes an event from event-svc or a search hit; both render the same
	// card, on the web and in the app (each passes its own link).
	let { event, cover, href = `/acara/${event.slug}` }: { event: GolanEvent | EventHit; cover?: string; href?: string } = $props();
	const city = $derived('tiers' in event ? event.venue?.city : event.city);
	const price = $derived(
		'tiers' in event ? lowestPrice(event.tiers ?? []) : event.minPrice ? (event.minPrice.idr === '0' ? 'Gratis' : `Mulai ${formatPrice(event.minPrice.idr)}`) : ''
	);
	const src = $derived(cover || placeholderCover((event as { category?: string }).category, event.id));
</script>

<a class="card ev" {href}>
	<div class="media">
		<img {src} alt="" width="800" height="450" loading="lazy" />
		{#if price}<span class="tag">{price}</span>{/if}
	</div>
	<div class="body">
		<h2 class="display">{event.title}</h2>
		<p class="meta"><Icon name="calendar" size={15} /> {formatShort(event.startsAt, event.timezone)}</p>
		<p class="meta"><Icon name="pin" size={15} /> {city || 'Online'}</p>
	</div>
</a>

<style>
	.ev { display: block; padding: 0; overflow: hidden; color: inherit; text-decoration: none; border-radius: var(--radius); }
	.ev:hover { transform: translateY(-4px); box-shadow: 0 18px 40px rgb(14 19 48 / 0.16); }
	.media { position: relative; overflow: hidden; aspect-ratio: 16 / 9; background: var(--color-primary-soft); }
	img { width: 100%; height: 100%; object-fit: cover; transition: transform 0.7s var(--ease-out); }
	.ev:hover img { transform: scale(1.06); }
	.tag {
		position: absolute; left: var(--space-3); bottom: var(--space-3); padding: 6px var(--space-3);
		border-radius: var(--radius-pill); background: var(--kuning); color: var(--tinta); font-weight: var(--weight-extrabold); font-size: var(--text-xs);
	}
	.body { padding: var(--space-4); }
	h2 { font-size: var(--text-base); margin-bottom: var(--space-2); display: -webkit-box; -webkit-line-clamp: 2; line-clamp: 2; -webkit-box-orient: vertical; overflow: hidden; }
	.meta { display: flex; align-items: center; gap: var(--space-2); margin: 0; font-size: var(--text-xs); color: var(--color-text-muted); }
</style>
