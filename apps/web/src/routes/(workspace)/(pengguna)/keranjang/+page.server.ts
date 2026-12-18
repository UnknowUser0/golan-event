import { fail } from '@sveltejs/kit';
import { api, friendly } from '#lib/server/api.ts';
import { eventBriefs } from '#lib/server/covers.ts';
import type { Order } from '@golan/ui/types';
import type { Actions, PageServerLoad } from './$types';

// The cart is the orders still waiting for payment: their seats are held until
// expiresAt. Ones that ran out of time stay in the list, in their own section.
export const load: PageServerLoad = async (event) => {
	const { orders = [] } = await api<{ orders?: Order[] }>(event, '/api/v1/me/orders');
	const cart = orders.filter((o) => o.status === 'ORDER_STATUS_PENDING_PAYMENT' || o.status === 'ORDER_STATUS_EXPIRED');
	return { orders: cart, briefs: await eventBriefs(event, cart.map((o) => o.eventId)), serverTime: Date.now() };
};

export const actions: Actions = {
	cancel: async (event) => {
		const id = String((await event.request.formData()).get('id') ?? '');
		try {
			await api(event, `/api/v1/orders/${encodeURIComponent(id)}/cancel`, { method: 'POST', body: {} });
		} catch (e) {
			return fail(400, { error: friendly(e) });
		}
		return { ok: 'Pesanan dibatalkan.' };
	}
};
