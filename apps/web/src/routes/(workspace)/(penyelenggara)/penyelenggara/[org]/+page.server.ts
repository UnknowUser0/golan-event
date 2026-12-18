import { mediaUrls } from '#lib/server/media.ts';
import { api } from '#lib/server/api.ts';
import { lastDays } from '#lib/series.ts';
import type { GolanEvent, Order } from '@golan/ui/types';
import type { PageServerLoad } from './$types';

type Sales = { orders?: Order[]; ticketsSold?: number; gross?: { idr: string } };

export const load: PageServerLoad = async (event) => {
	const { orgBase } = await event.parent();
	const id = encodeURIComponent(event.params.org);
	const role = orgBase.role;
	const money = role === 'ROLE_OWNER' || role === 'ROLE_FINANCE';
	// The list is paged on the server; the numbers above it come from the 50 newest events.
	const token = event.url.searchParams.get('halaman') ?? '';
	const [list, recent] = await Promise.all([
		api<{ events?: GolanEvent[]; nextPageToken?: string }>(event, `/api/v1/organizations/${id}/events?pageSize=8${token ? `&pageToken=${encodeURIComponent(token)}` : ''}`),
		api<{ events?: GolanEvent[]; nextPageToken?: string }>(event, `/api/v1/organizations/${id}/events?pageSize=50`)
	]);
	const events = recent.events ?? [];
	const covers = await mediaUrls(event, (list.events ?? []).map((e) => e.coverMediaId));
	const balance = money
		? await api<{ pending?: { idr: string }; available?: { idr: string }; paidOut?: { idr: string } }>(event, `/api/v1/organizations/${id}/balance`).catch(() => null) // the page still loads if the ledger is down
		: null;
	// Sales come from each published event's order list (the 8 newest). Fine for a
	// small organizer; past ~50 events a sales summary endpoint is the better source.
	const live = events.filter((e) => e.status === 'EVENT_STATUS_PUBLISHED').slice(0, 8);
	const sales = money ? await Promise.all(live.map((e) => api<Sales>(event, `/api/v1/events/${encodeURIComponent(e.id)}/orders?pageSize=100`).catch(() => ({}) as Sales))) : [];
	const issued = sales.flatMap((s) => (s.orders ?? []).filter((o) => o.status === 'ORDER_STATUS_ISSUED'));
	return {
		events,
		rows: list.events ?? [],
		covers,
		next: list.nextPageToken ?? '',
		first: !!token,
		more: !!recent.nextPageToken,
		balance,
		stats: money
			? {
					tickets: sales.reduce((n, s) => n + (s.ticketsSold ?? 0), 0),
					gross: sales.reduce((n, s) => n + Number(s.gross?.idr ?? 0), 0),
					daily: lastDays(issued.map((o) => ({ at: o.paidAt ?? o.createdAt, v: o.quantity })), 14),
					byEvent: live.map((e, i) => ({ label: e.title, value: Number(sales[i].gross?.idr ?? 0), href: `/penyelenggara/${event.params.org}/acara/${e.id}` })).sort((a, b) => b.value - a.value)
				}
			: null
	};
};
