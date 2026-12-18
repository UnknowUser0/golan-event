<script lang="ts">
	import { placeholderCover } from '@golan/ui/images';
	// The picture of the event behind an order; a patterned placeholder when it has none.
	let { src = '', id = '', size = 'md' }: { src?: string; id?: string; size?: 'sm' | 'md' | 'lg' } = $props();
</script>

<span class="th {size}"><img src={src || placeholderCover('', id)} alt="" loading="lazy" decoding="async" width="320" height="240" /></span>

<style>
	.th { display: block; flex: none; overflow: hidden; border: 2px solid var(--color-text); border-radius: 12px; background: var(--color-primary-soft); aspect-ratio: 4 / 3; box-shadow: 3px 3px 0 var(--color-text); }
	.sm { width: 4.5rem; border-radius: 9px; box-shadow: 2px 2px 0 var(--color-text); }
	.md { width: 8.5rem; }
	.lg { width: 100%; aspect-ratio: 16 / 7; }
	img { display: block; width: 100%; height: 100%; object-fit: cover; }
</style>
