import type { RequestEvent } from '@sveltejs/kit';
import type { GolanEvent } from '@golan/ui/types';
import { api } from './api.ts';
import { mediaUrls } from './media.ts';

export type EventBrief = { cover: string; city: string; venue: string; startsAt: string; timezone: string; slug: string };

/** Cover and place for the events behind orders, so a list of orders can show a picture. One call per distinct event; an event that cannot be read just has no picture. */
export async function eventBriefs(event: RequestEvent, ids: string[]): Promise<Record<string, EventBrief>> {
	const unique = [...new Set(ids.filter(Boolean))];
	const events = await Promise.all(
		unique.map((id) => api<{ event: GolanEvent }>(event, `/api/public/v1/events/${encodeURIComponent(id)}`).then((r) => r.event).catch(() => null))
	);
	const found = events.filter((e): e is GolanEvent => !!e);
	const media = await mediaUrls(event, found.map((e) => e.coverMediaId));
	return Object.fromEntries(
		found.map((e) => [e.id, { cover: media[e.coverMediaId]?.card ?? '', city: e.venue?.city ?? '', venue: e.venue?.name ?? '', startsAt: e.startsAt, timezone: e.timezone, slug: e.slug }])
	);
}
