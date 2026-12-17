import { api } from '#lib/server/api.ts';
import { mediaUrls } from '#lib/server/media.ts';
import type { EventHit, GolanEvent, Ticket } from '@golan/ui/types';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => {
	const q = new URLSearchParams({ pageSize: '24' });
	const city = event.url.searchParams.get('kota');
	const page = event.url.searchParams.get('halaman');
	if (city) q.set('city', city);
	if (page) q.set('pageToken', page);
	const res = await api<{ events?: GolanEvent[]; nextPageToken?: string }>(event, `/api/public/v1/events?${q}`);
	const events = res.events ?? [];
	return {
		events,
		next: res.nextPageToken ?? '',
		city: city ?? '',
		covers: await mediaUrls(event, events.map((e) => e.coverMediaId)),
		forYou: page ? null : forYou(event)
	};
};

/**
 * "Untukmu": events like the ones the signed-in person holds tickets for.
 * Streamed and optional: no tickets, or search down, simply hides the row.
 */
async function forYou(event: Parameters<PageServerLoad>[0]) {
	const none = { hits: [] as EventHit[], covers: {} as Record<string, Record<string, string>> };
	if (!(await event.locals.logtoClient.isAuthenticated())) return none;
	try {
		const { tickets = [] } = await api<{ tickets?: Ticket[] }>(event, '/api/v1/me/tickets');
		const seeds = [...new Set(tickets.map((t) => t.eventId))].slice(0, 20); // search-svc's cap
		if (!seeds.length) return none;
		const q = seeds.map((id) => `seed_event_ids=${encodeURIComponent(id)}`).join('&');
		const { hits = [] } = await api<{ hits?: EventHit[] }>(event, `/api/public/v1/recommendations?${q}&limit=4`);
		return { hits, covers: await mediaUrls(event, hits.map((h) => h.coverMediaId)) };
	} catch {
		return none;
	}
}
