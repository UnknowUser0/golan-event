<script lang="ts">
	import { formatShort, lowestPrice, formatPrice } from '@golan/ui/format';
	import type { EventHit, GolanEvent } from '@golan/ui/types';
	import { placeholderCover } from './images';
	import Icon from './Icon.svelte';
	// Takes an event from event-svc or a search hit; both render the same
	// card, on the web and in the app (each passes its own link).
	let { event, cover, href = `/acara/${event.slug}`, status }: { event: GolanEvent | EventHit; cover?: string; href?: string; status?: { label: string; tone: string } | null } = $props();
	const city = $derived('tiers' in event ? event.venue?.city : event.city);
	const price = $derived(
		'tiers' in event ? lowestPrice(event.tiers ?? []) : event.minPrice ? (event.minPrice.idr === '0' ? 'Gratis' : `Mulai ${formatPrice(event.minPrice.idr)}`) : ''
	);
	const src = $derived(cover || placeholderCover((event as { category?: string }).category, event.id));
</script>

<!-- A polaroid: white frame, photo, title, and a price sticker on the corner.
     The lean comes from the grid (--tilt, --lift) and straightens on hover. -->
<a class="card ev" {href}>
	{#if price}<span class="tag">{price}</span>{/if}
	<div class="media">
		{#if status}<span class="st {status.tone}">{status.label}</span>{/if}
		<img {src} alt="" width="800" height="600" loading="lazy" decoding="async" />
	</div>
	<div class="body">
		<h2 class="display">{event.title}</h2>
		<p class="meta"><Icon name="calendar" size={15} /> {formatShort(event.startsAt, event.timezone)}</p>
		<p class="meta"><Icon name="pin" size={15} /> {city || 'Online'}</p>
	</div>
</a>

<style>
	.ev {
		position: relative; display: block; padding: 10px 10px 4px; color: inherit; text-decoration: none; border-radius: 6px;
		rotate: var(--tilt, 0deg); translate: 0 var(--lift, 0px);
		transition: rotate 0.5s var(--ease-out), translate 0.5s var(--ease-out), box-shadow 0.5s var(--ease-out);
	}
	.ev:hover, .ev:focus-visible { rotate: 0deg; translate: 0 -6px; box-shadow: 0 20px 34px -18px rgb(14 19 48 / 0.5); }
	.media { position: relative; overflow: hidden; aspect-ratio: 4 / 3; background: var(--color-primary-soft); }
	img { width: 100%; height: 100%; object-fit: cover; }
	.tag {
		position: absolute; right: -8px; top: -12px; z-index: 1; padding: 5px var(--space-3); rotate: 6deg;
		border-radius: var(--radius-pill); background: var(--kuning); color: var(--tinta); border: 2px solid var(--color-surface);
		font-weight: var(--weight-extrabold); font-size: var(--text-xs);
	}
	.st { position: absolute; left: 8px; top: 8px; z-index: 1; padding: 4px 10px; border-radius: var(--radius-pill); font-size: var(--text-xs); font-weight: var(--weight-extrabold); background: var(--tinta); color: #fff; }
	.st.urgent { background: var(--merah-muda); color: var(--tinta); }
	.st.warn { background: var(--oranye); color: var(--tinta); }
	.st.good { background: var(--kuning); color: var(--tinta); }
	.body { padding: var(--space-3) var(--space-1) var(--space-3); }
	h2 { font-size: 1.15rem; margin-bottom: var(--space-2); display: -webkit-box; -webkit-line-clamp: 2; line-clamp: 2; -webkit-box-orient: vertical; overflow: hidden; }
	.meta { display: flex; align-items: center; gap: var(--space-2); margin: 0; font-size: var(--text-xs); color: var(--color-text-muted); }
</style>
