import { error, fail } from '@sveltejs/kit';
import { CENTRIFUGO_PUBLIC_URL } from '$app/env/private';
import { api, ApiError, friendly } from '#lib/server/api.ts';
import type { CheckinStats, GolanEvent, ScanResponse } from '@golan/ui/types';
import type { Actions, PageServerLoad } from './$types';

const base = (id: string) => `/api/v1/events/${encodeURIComponent(id)}/checkin`;

export const load: PageServerLoad = async (event) => {
	let ev: GolanEvent;
	let stats: CheckinStats;
	try {
		[ev, stats] = await Promise.all([
			api<{ event: GolanEvent }>(event, `/api/public/v1/events/${encodeURIComponent(event.params.id)}`).then((r) => r.event),
			api<CheckinStats>(event, `${base(event.params.id)}/stats`)
		]);
	} catch (e) {
		if (e instanceof ApiError && e.status === 404) error(404, 'Acara tidak ditemukan');
		if (e instanceof ApiError && (e.status === 403 || e.status === 401)) error(403, 'Halaman ini untuk pemilik dan petugas check-in acara.');
		throw e;
	}
	if (ev.organizationId !== event.params.org) error(404, 'Acara tidak ditemukan');
	return { ev, stats, realtimeUrl: CENTRIFUGO_PUBLIC_URL };
};

export const actions: Actions = {
	scan: async (event) => {
		const f = await event.request.formData();
		const payload = String(f.get('payload') ?? '').trim();
		const deviceId = String(f.get('device') ?? '').slice(0, 60);
		if (!payload) return fail(400, { error: 'Pindai QR tiket dulu.' });
		try {
			return { scan: await api<ScanResponse>(event, `${base(event.params.id)}/scan`, { method: 'POST', body: { payload, deviceId } }) };
		} catch (e) {
			return fail(400, { error: friendly(e) });
		}
	}
};
