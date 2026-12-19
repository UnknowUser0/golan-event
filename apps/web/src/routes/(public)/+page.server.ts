import { FEE_BPS, FEE_FLAT_IDR, PAYOUT_DAY, PAYOUT_HOLD_DAYS } from '$app/env/private';
import { api } from '#lib/server/api.ts';
import { mediaUrls } from '#lib/server/media.ts';
import { eventStatus, type EventStatus } from '#lib/eventStatus.ts';
import type { EventHit, GolanEvent, Organization, Partner, SearchResponse, Ticket } from '@golan/ui/types';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => {
	const q = new URLSearchParams({ pageSize: '24' });
	const city = event.url.searchParams.get('kota');
	const page = event.url.searchParams.get('halaman');
	if (city) q.set('city', city);
	if (page) q.set('pageToken', page);
	const res = await api<{ events?: GolanEvent[]; nextPageToken?: string }>(event, `/api/public/v1/events?${q}`);
	const events = res.events ?? [];
	const [covers, labels, cities, orgs] = await Promise.all([
		mediaUrls(event, events.map((e) => e.coverMediaId)),
		statuses(event, events, Date.now()),
		cityList(event),
		organizers(event, events)
	]);
	const partners = await partnerList(event);
	return {
		events,
		next: res.nextPageToken ?? '',
		city: city ?? '',
		covers,
		statuses: labels,
		cities,
		orgs,
		partners,
		// Fee numbers come from env so a change is a config edit, not a deploy of copy.
		fees: FEE_BPS && FEE_FLAT_IDR ? { bps: Number(FEE_BPS), flat: Number(FEE_FLAT_IDR), payoutDay: Number(PAYOUT_DAY) || 0, holdDays: Number(PAYOUT_HOLD_DAYS) || 0 } : null,
		// shortcut: no source for these yet; the page hides each block while its list is empty.
		testimonials: [] as { quote: string; name: string; role: string }[],
		forYou: page ? null : forYou(event)
	};
};

/** Label per event ("Hampir habis", "Sold out"…). Availability is optional: without it only date/queue labels show. */
async function statuses(event: Parameters<PageServerLoad>[0], events: GolanEvent[], now: number) {
	const ids = events.flatMap((e) => (e.tiers ?? []).map((t) => `tier_ids=${encodeURIComponent(t.id)}`));
	const left: Record<string, number> = ids.length
		? await api<{ tiers?: { tierId: string; remaining: number }[] }>(event, `/api/public/v1/availability?${ids.join('&')}`)
				.then((r) => Object.fromEntries((r.tiers ?? []).map((a) => [a.tierId, a.remaining ?? 0])))
				.catch(() => ({}))
		: {};
	const out: Record<string, EventStatus> = {};
	for (const e of events) {
		const s = eventStatus({ startsAt: e.startsAt, waitingRoom: e.waitingRoom, tiers: e.tiers ?? [] }, left, now);
		if (s) out[e.id] = s;
	}
	return out;
}

/** Organizers behind the listed events (public profile + logo). Any failure just leaves the strip out. */
async function organizers(event: Parameters<PageServerLoad>[0], events: GolanEvent[]) {
	const ids = [...new Set(events.map((e) => e.organizationId))].slice(0, 8);
	const found = (
		await Promise.all(ids.map((id) => api<{ organization: Organization }>(event, `/api/public/v1/organizations/${encodeURIComponent(id)}`).then((r) => r.organization).catch(() => null)))
	).filter((o): o is Organization => !!o);
	const logos = await mediaUrls(event, found.map((o) => o.logoMediaId));
	return found.map((o) => ({ id: o.id, name: o.name, logo: logos[o.logoMediaId]?.square ?? '' }));
}

/** Direct partners with their logo URLs. Failure just hides the section. */
async function partnerList(event: Parameters<PageServerLoad>[0]) {
	try {
		const { partners = [] } = await api<{ partners?: Partner[] }>(event, '/api/public/v1/partners');
		const logos = await mediaUrls(event, partners.map((p) => p.logoMediaId));
		return partners.map((p) => ({ id: p.id, name: p.name, url: p.websiteUrl ?? '', logo: logos[p.logoMediaId]?.square ?? '' })).filter((p) => p.logo);
	} catch {
		return [];
	}
}

/** Cities that have events, from the search facets. Search down just hides the filter. */
async function cityList(event: Parameters<PageServerLoad>[0]) {
	try {
		const r = await api<SearchResponse>(event, '/api/public/v1/search/events?pageSize=1');
		return (r.cities ?? []).filter((c) => c.value).sort((a, b) => Number(b.count) - Number(a.count)).map((c) => c.value);
	} catch {
		return [] as string[];
	}
}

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
