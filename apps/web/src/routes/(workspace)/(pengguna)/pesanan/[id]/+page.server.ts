import { error, fail } from '@sveltejs/kit';
import { CENTRIFUGO_PUBLIC_URL } from '$app/env/private';
import { api, ApiError, friendly } from '#lib/server/api.ts';
import { eventBriefs } from '#lib/server/covers.ts';
import { qrSvg } from '#lib/server/qr.ts';
import type { Order } from '@golan/ui/types';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => {
	let r: { order: Order; serverTime: string; realtimeToken?: string; realtimeSubscriptionToken?: string; realtimeChannel?: string };
	try {
		r = await api(event, `/api/v1/orders/${encodeURIComponent(event.params.id)}`);
	} catch (e) {
		// 401 and 404 alike: an order is only visible to its buyer.
		if (e instanceof ApiError && (e.status === 404 || e.status === 401 || e.status === 403)) error(404, 'Pesanan tidak ditemukan');
		throw e;
	}
	const o = r.order;
	const pending = o.status === 'ORDER_STATUS_PENDING_PAYMENT';
	return {
		order: o,
		brief: (await eventBriefs(event, [o.eventId]))[o.eventId] ?? null,
		// The countdown runs on the server's clock (spec §7): the browser only
		// adds the time elapsed since this response.
		msLeft: pending && o.expiresAt ? Date.parse(o.expiresAt) - Date.parse(r.serverTime) : 0,
		qr: pending && o.charge?.qrString ? await qrSvg(o.charge.qrString) : '',
		// Live status while unpaid; without tokens (mock, or Centrifugo off) the page just polls.
		rt: pending && r.realtimeToken ? { url: CENTRIFUGO_PUBLIC_URL, token: r.realtimeToken, subToken: r.realtimeSubscriptionToken ?? '', channel: r.realtimeChannel ?? '' } : null
	};
};

export const actions: Actions = {
	cancel: async (event) => {
		try {
			await api(event, `/api/v1/orders/${encodeURIComponent(event.params.id)}/cancel`, { method: 'POST', body: {} });
		} catch (e) {
			return fail(400, { error: friendly(e) });
		}
		return { ok: 'Pesanan dibatalkan.' };
	}
};
