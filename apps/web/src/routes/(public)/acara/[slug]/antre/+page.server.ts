import { error, fail, redirect, type RequestEvent } from '@sveltejs/kit';
import { CENTRIFUGO_PUBLIC_URL, TURNSTILE_SITE_KEY } from '$app/env/private';
import { api, ApiError, friendly } from '#lib/server/api.ts';
import type { GolanEvent, Order, QueueStatus } from '@golan/ui/types';
import type { Actions, PageServerLoad } from './$types';

async function loadEvent(event: RequestEvent<{ slug: string }>): Promise<GolanEvent> {
	try {
		return (await api<{ event: GolanEvent }>(event, `/api/public/v1/events/${encodeURIComponent(event.params.slug)}`)).event;
	} catch (e) {
		if (e instanceof ApiError && e.status === 404) error(404, 'Acara tidak ditemukan');
		throw e;
	}
}

const queueStatus = async (event: RequestEvent, id: string) =>
	(await api<{ status: QueueStatus }>(event, `/api/v1/events/${id}/queue`)).status;

export const load: PageServerLoad = async (event) => {
	if (!(await event.locals.logtoClient.isAuthenticated())) {
		redirect(303, `/masuk?kembali=${encodeURIComponent(event.url.pathname)}`);
	}
	const ev = await loadEvent(event);
	if (!ev.waitingRoom) redirect(303, `/acara/${event.params.slug}`);
	const ids = (ev.tiers ?? []).map((t) => `tier_ids=${encodeURIComponent(t.id)}`).join('&');
	const [status, left] = await Promise.all([
		queueStatus(event, ev.id),
		ids
			? api<{ tiers?: { tierId: string; remaining: number }[] }>(event, `/api/public/v1/availability?${ids}`)
					.then((r) => Object.fromEntries((r.tiers ?? []).map((a) => [a.tierId, a.remaining ?? 0])))
					.catch(() => ({}) as Record<string, number>)
			: ({} as Record<string, number>)
	]);
	return {
		ev,
		status,
		left,
		siteKey: TURNSTILE_SITE_KEY,
		realtimeUrl: CENTRIFUGO_PUBLIC_URL,
		buyKey: crypto.randomUUID()
	};
};

export const actions: Actions = {
	masuk: async (event) => {
		const ev = await loadEvent(event);
		const f = await event.request.formData();
		try {
			await api(event, `/api/v1/events/${ev.id}/queue`, {
				method: 'POST',
				body: { turnstileToken: String(f.get('cf-turnstile-response') ?? '') }
			});
		} catch (e) {
			return fail(400, { error: friendly(e), tierId: '' });
		}
		return { joined: true };
	},
	beli: async (event) => {
		const ev = await loadEvent(event);
		const f = await event.request.formData();
		let order: Order;
		try {
			// The token is read here, server-side, at the moment of buying: it
			// is bound to this account and short-lived, so a stale page can't
			// send an old one.
			const st = await queueStatus(event, ev.id);
			if (st.state !== 'QUEUE_STATE_ADMITTED') return fail(400, { error: 'Giliranmu belum tiba atau sudah lewat.', tierId: '' });
			order = (
				await api<{ order: Order }>(event, '/api/v1/orders', {
					method: 'POST',
					body: {
						tierId: String(f.get('tierId') ?? ''),
						quantity: Math.trunc(Number(f.get('quantity') ?? 1)),
						promoCode: String(f.get('promoCode') ?? '').trim().toUpperCase(),
						idempotencyKey: String(f.get('key') ?? ''),
						admissionToken: st.admissionToken
					}
				})
			).order;
		} catch (e) {
			return fail(400, { error: friendly(e), tierId: String(f.get('tierId') ?? '') });
		}
		redirect(303, `/pesanan/${order.id}`);
	}
};
