import { error, redirect } from '@sveltejs/kit';
import { api, ApiError } from '#lib/server/api.ts';
import type { GolanEvent } from '@golan/ui/types';
import type { PageServerLoad } from './$types';

type Row = { ticketId: string; holderName: string; tierName: string; code: string; checkedInAt?: string; qrKey?: string };

export const load: PageServerLoad = async (event) => {
	if (!(await event.locals.logtoClient.isAuthenticated())) redirect(303, `/masuk?kembali=${encodeURIComponent(event.url.pathname)}`);
	const id = encodeURIComponent(event.params.id);
	try {
		const [ev, manifest] = await Promise.all([
			api<{ event: GolanEvent }>(event, `/api/public/v1/events/${id}`).then((r) => r.event),
			api<{ tickets?: Row[] }>(event, `/api/v1/events/${id}/checkin/manifest`)
		]);
		if (ev.organizationId !== event.params.org) error(404, 'Acara tidak ditemukan');
		// The manifest carries each ticket's QR secret for offline scanners; this list never needs it.
		const people = (manifest.tickets ?? []).map(({ qrKey: _drop, ...p }) => p);
		return { ev, people };
	} catch (e) {
		if (e instanceof ApiError && (e.status === 403 || e.status === 401)) error(403, 'Daftar peserta untuk pemilik dan petugas check-in acara.');
		if (e instanceof ApiError && e.status === 404) error(404, 'Acara tidak ditemukan');
		throw e;
	}
};
