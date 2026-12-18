import { api, ApiError, formAction } from '#lib/server/api.ts';
import { eventRef } from '#lib/admin.ts';
import type { GolanEvent } from '@golan/ui/types';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => {
	await event.parent();
	const r = await api<{ events?: GolanEvent[] }>(event, '/api/v1/admin/events/hidden?pageSize=100');
	return { hidden: r.events ?? [] };
};

export const actions: Actions = {
	hide: formAction(async (f, ev) => {
		const ref = eventRef(String(f.get('event') ?? ''));
		const reason = String(f.get('reason') ?? '').trim();
		if (!ref) throw 'Pilih acara yang akan disembunyikan.';
		if (!reason) throw 'Tulis alasannya. Penyelenggara akan melihatnya.';
		// The public read resolves a slug to the id; hidden or draft events 404 there.
		const found = await api<{ event: GolanEvent }>(ev, `/api/public/v1/events/${encodeURIComponent(ref)}`).catch((e) => {
			if (e instanceof ApiError && e.status === 404) throw 'Acara tidak ditemukan atau sudah tidak tayang.';
			throw e;
		});
		await api(ev, `/api/v1/admin/events/${encodeURIComponent(found.event.id)}:moderate`, { method: 'POST', body: { hide: true, reason } });
	}, 'Acara disembunyikan.'),
	restore: formAction((f, ev) =>
		api(ev, `/api/v1/admin/events/${encodeURIComponent(String(f.get('id') ?? ''))}:moderate`, { method: 'POST', body: { hide: false } }), 'Acara ditayangkan lagi.')
};
