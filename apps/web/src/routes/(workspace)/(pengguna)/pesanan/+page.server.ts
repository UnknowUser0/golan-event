import { redirect } from '@sveltejs/kit';
import { api } from '#lib/server/api.ts';
import { eventBriefs } from '#lib/server/covers.ts';
import type { Order } from '@golan/ui/types';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => {
	if (!(await event.locals.logtoClient.isAuthenticated())) redirect(303, `/masuk?kembali=${encodeURIComponent(event.url.pathname)}`);
	const page = event.url.searchParams.get('page') ?? '';
	const q = new URLSearchParams({ pageSize: '15' });
	if (page) q.set('pageToken', page);
	const { orders = [], nextPageToken = '' } = await api<{ orders?: Order[]; nextPageToken?: string }>(event, `/api/v1/me/orders?${q}`);
	return { orders, briefs: await eventBriefs(event, orders.map((o) => o.eventId)), next: nextPageToken, page };
};
