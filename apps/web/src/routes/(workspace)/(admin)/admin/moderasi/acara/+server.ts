import { json } from '@sveltejs/kit';
import { api } from '#lib/server/api.ts';
import { mediaUrls } from '#lib/server/media.ts';
import type { SearchResponse } from '@golan/ui/types';
import type { RequestHandler } from './$types';

// Events on sale, for the moderation picker. Only events that can still be hidden show up:
// hidden and draft events are not in the public search.
export const GET: RequestHandler = async (event) => {
	const p = event.url.searchParams;
	const page = Math.max(1, Math.min(50, Math.trunc(Number(p.get('page') ?? 1)) || 1));
	const q = new URLSearchParams({ q: (p.get('q') ?? '').trim().slice(0, 80), page: String(page), pageSize: '12', sort: 'SORT_SOONEST' });
	const r = await api<SearchResponse>(event, `/api/public/v1/search/events?${q}`);
	const hits = r.hits ?? [];
	const covers = await mediaUrls(event, hits.map((h) => h.coverMediaId));
	return json({
		events: hits.map((h) => ({ id: h.id, title: h.title, slug: h.slug, city: h.city, venue: h.venueName, startsAt: h.startsAt, timezone: h.timezone, category: h.category, cover: covers[h.coverMediaId]?.card ?? '' })),
		next: page < r.totalPages ? page + 1 : 0
	});
};
