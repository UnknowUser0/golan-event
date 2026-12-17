import { error, fail } from '@sveltejs/kit';
import { api, ApiError, friendly } from '#lib/server/api.ts';
import { eventFromForm, tierFromForm } from '#lib/server/forms.ts';
import { mediaUrls } from '#lib/server/media.ts';
import type { GolanEvent } from '#lib/types.ts';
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
	const covers = await mediaUrls(event, [ev.coverMediaId]);
	return { ev, cover: covers[ev.coverMediaId]?.card ?? '' };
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
	update: act((f, ev) => api(ev, `/api/v1/events/${id(ev)}`, { method: 'PATCH', body: { id: ev.params.id, ...eventFromForm(f) } }), 'Perubahan disimpan.'),
	tier: act(async (f, ev) => {
		const tz = (await load_event(ev as never)).timezone || 'Asia/Jakarta';
		return api(ev, `/api/v1/events/${id(ev)}/tiers`, { method: 'PUT', body: tierFromForm(f, tz) });
	}, 'Tiket disimpan.'),
	deleteTier: act((f, ev) => api(ev, `/api/v1/events/${id(ev)}/tiers/${encodeURIComponent(String(f.get('id')))}`, { method: 'DELETE' }), 'Tiket dihapus.'),
	publish: act((_, ev) => api(ev, `/api/v1/events/${id(ev)}:publish`, { method: 'POST', body: {} }), 'Acara sudah tayang.'),
	cancel: act((_, ev) => api(ev, `/api/v1/events/${id(ev)}:cancel`, { method: 'POST', body: {} }), 'Acara dibatalkan.')
};
