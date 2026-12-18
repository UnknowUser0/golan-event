<script lang="ts">
	import { formatShort, lowestPrice, formatPrice } from '@golan/ui/format';
	import type { EventHit, GolanEvent } from '@golan/ui/types';
	// Takes an event from event-svc or a search hit; both render the same
	// card, on the web and in the app (each passes its own link).
	// Placeholder cover when an event has no image: one brand colour per event.
	const tints = ['var(--merah-muda)', 'var(--kuning)', 'var(--oranye)', 'var(--biru)'];
	let { event, cover, href = `/acara/${event.slug}` }: { event: GolanEvent | EventHit; cover?: string; href?: string } = $props();
	const city = $derived('tiers' in event ? event.venue?.city : event.city);
	const price = $derived(
		'tiers' in event ? lowestPrice(event.tiers ?? []) : event.minPrice ? (event.minPrice.idr === '0' ? 'Gratis' : `Mulai ${formatPrice(event.minPrice.idr)}`) : ''
	);
</script>

<a class="card ev" {href}>
	{#if cover}
		<img src={cover} alt="" width="800" height="450" loading="lazy" />
	{:else}
		<div class="ph" aria-hidden="true" style="background:{tints[(event.id?.charCodeAt(0) ?? 0) % 4]}"></div>
	{/if}
	<div class="body">
		<p class="muted when">{formatShort(event.startsAt, event.timezone)} · {city || 'Online'}</p>
		<h2 class="display">{event.title}</h2>
		{#if price}<span class="badge">{price}</span>{/if}
	</div>
</a>

<style>
	.ev { display: block; padding: 0; overflow: hidden; color: inherit; text-decoration: none; }
	.ev { transition: transform var(--duration-base) var(--ease-out); border-radius: var(--radius); }
	.ev:hover { transform: translateY(-3px); }
	img, .ph { aspect-ratio: 16 / 9; width: 100%; object-fit: cover; background: var(--color-primary-soft); }
	.body { padding: var(--space-4); }
	.when { font-size: var(--text-xs); margin-bottom: var(--space-1); }
	h2 { font-size: var(--text-base); }
</style>
