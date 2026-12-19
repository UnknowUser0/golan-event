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

/**
 * Deletes files that are no longer used, e.g. the old photo after a new one is saved, so storage does not
 * pile up. Best effort: the save already went through, so a file that cannot be deleted (someone else
 * uploaded it, storage is down) is left behind rather than failing the page.
 */
export async function dropMedia(event: RequestEvent, old: (string | null | undefined)[], keep: (string | null | undefined)[] = []): Promise<void> {
	const gone = [...new Set(old.filter((id): id is string => !!id && !keep.includes(id)))];
	await Promise.all(gone.map((id) => api(event, `/api/v1/media/${encodeURIComponent(id)}`, { method: 'DELETE' }).catch((e) => console.error('dropMedia', id, e))));
}
