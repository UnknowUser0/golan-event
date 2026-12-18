import { api } from '#lib/server/api.ts';
import type { Order, Ticket } from '@golan/ui/types';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => {
	const [t, o] = await Promise.all([
		api<{ tickets?: Ticket[] }>(event, '/api/v1/me/tickets'),
		api<{ orders?: Order[] }>(event, '/api/v1/me/orders')
	]);
	const now = Date.now();
	const upcoming = (t.tickets ?? [])
		.filter((x) => Date.parse(x.eventEndsAt) > now && x.status !== 'TICKET_STATUS_VOID')
		.sort((a, b) => Date.parse(a.eventStartsAt) - Date.parse(b.eventStartsAt));
	const unpaid = (o.orders ?? []).filter((x) => x.status === 'ORDER_STATUS_PENDING_PAYMENT');
	return { upcoming: upcoming.slice(0, 4), tickets: upcoming.length, unpaid: unpaid.length, orders: (o.orders ?? []).length };
};
