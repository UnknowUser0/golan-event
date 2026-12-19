import { error, fail } from '@sveltejs/kit';
import { api, ApiError, friendly } from '#lib/server/api.ts';
import { localToISO } from '@golan/ui/format';
import { eventFromForm, tierFromForm } from '#lib/server/forms.ts';
import { dropMedia, mediaUrls } from '#lib/server/media.ts';
import type { GolanEvent, Order, Promo } from '@golan/ui/types';
import type { Actions, PageServerLoad } from './$types';

const load_event = async (event: Parameters<PageServerLoad>[0]) => {
	try {
		return (await api<{ event: GolanEvent }>(event, `/api/public/v1/events/${encodeURIComponent(event.params.id)}`)).event;
	} catch (e) {
		if (e instanceof ApiError && e.status === 404) error(404, 'Acara tidak ditemukan');
		throw e;
	}
};

export const load: PageServerLoad = async (event) => {
	const ev = await load_event(event);
	if (ev.organizationId !== event.params.org) error(404, 'Acara tidak ditemukan');
	const eid = encodeURIComponent(ev.id);
	const page = event.url.searchParams.get('halaman') ?? '';
	const [covers, sales, promos] = await Promise.all([
		mediaUrls(event, [ev.coverMediaId]),
		// Staff without the finance role get 403 here: hide the section, keep the page.
		api<{ orders?: Order[]; nextPageToken?: string; ticketsSold?: number; gross?: { idr: string } }>(
			event, `/api/v1/events/${eid}/orders?page_size=50&page_token=${encodeURIComponent(page)}`
		).catch(() => null),
		api<{ promos?: Promo[] }>(event, `/api/v1/events/${eid}/promos`).then((r) => r.promos ?? []).catch(() => null)
	]);
	return { ev, cover: covers[ev.coverMediaId]?.card ?? '', sales, promos };
};

const id = (e: { params: { id: string } }) => encodeURIComponent(e.params.id);

const act = (fn: (f: FormData, event: Parameters<Actions[string]>[0]) => Promise<unknown>, done: string) =>
	(async (event) => {
		try {
			await fn(await event.request.formData(), event);
			return { ok: done };
		} catch (e) {
			return fail(400, { error: friendly(e) });
		}
	}) satisfies Actions[string];

export const actions: Actions = {
	update: act(async (f, ev) => {
		const before = (await load_event(ev as never)).coverMediaId;
		const body = eventFromForm(f);
		await api(ev, `/api/v1/events/${id(ev)}`, { method: 'PATCH', body: { id: ev.params.id, ...body } });
		await dropMedia(ev, [before], [body.coverMediaId]);
	}, 'Perubahan disimpan.'),
	tier: act(async (f, ev) => {
		const tz = (await load_event(ev as never)).timezone || 'Asia/Jakarta';
		return api(ev, `/api/v1/events/${id(ev)}/tiers`, { method: 'PUT', body: tierFromForm(f, tz) });
	}, 'Tiket disimpan.'),
	deleteTier: act((f, ev) => api(ev, `/api/v1/events/${id(ev)}/tiers/${encodeURIComponent(String(f.get('id')))}`, { method: 'DELETE' }), 'Tiket dihapus.'),
	publish: act((_, ev) => api(ev, `/api/v1/events/${id(ev)}:publish`, { method: 'POST', body: {} }), 'Acara sudah tayang.'),
	promo: act(async (f, ev) => {
		const tz = (await load_event(ev as never)).timezone || 'Asia/Jakarta';
		const at = (k: string) => (f.get(k) ? localToISO(String(f.get(k)), tz) : undefined);
		const kind = String(f.get('kind'));
		const value = Math.trunc(Number(f.get('value') ?? 0));
		return api(ev, `/api/v1/events/${id(ev)}/promos`, {
			method: 'POST',
			body: { promo: {
				code: String(f.get('code') ?? '').trim().toUpperCase(),
				// Percent is entered as 10 (%) and stored in basis points.
				...(kind === 'percent' ? { percentBps: value * 100 } : { amountOff: { idr: String(value) } }),
				maxUses: Math.trunc(Number(f.get('maxUses') ?? 0)),
				startsAt: at('startsAt'),
				endsAt: at('endsAt')
			} }
		});
	}, 'Kode promo dibuat.'),
	cancel: act((_, ev) => api(ev, `/api/v1/events/${id(ev)}:cancel`, { method: 'POST', body: {} }), 'Acara dibatalkan.')
};
