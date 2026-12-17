import type { Media } from '@golan/ui/types';
import { api } from './api.ts';

/**
 * Card image URLs for media ids (public images only), like the web's.
 * ponytail: one call per id, in parallel — add a batch RPC when lists grow.
 */
export async function covers(ids: string[]): Promise<Record<string, string>> {
	const unique = [...new Set(ids.filter(Boolean))];
	const found = await Promise.all(
		unique.map((id) =>
			api<{ media: Media }>(`/api/public/v1/media/${encodeURIComponent(id)}`, { anonymous: true })
				.then((r) => [id, r.media.urls?.card ?? ''] as const)
				.catch(() => [id, ''] as const)
		)
	);
	return Object.fromEntries(found);
}
