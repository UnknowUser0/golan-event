import type { RequestEvent } from '@sveltejs/kit';
import type { Media } from '@golan/ui/types';
import { api } from './api.ts';

/**
 * Image URLs for media ids (public images only; others resolve to nothing).
 * ponytail: one GetMedia call per id (in parallel) — add a batch RPC or
 * cache when listing pages grow past ~24 cards.
 */
export async function mediaUrls(event: RequestEvent, ids: string[]): Promise<Record<string, Record<string, string>>> {
	const unique = [...new Set(ids.filter(Boolean))];
	const found = await Promise.all(
		unique.map((id) =>
			api<{ media: Media }>(event, `/api/public/v1/media/${encodeURIComponent(id)}`)
				.then((r) => [id, r.media.urls ?? {}] as const)
				.catch(() => [id, {}] as const)
		)
	);
	return Object.fromEntries(found);
}
