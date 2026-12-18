import { error, redirect } from '@sveltejs/kit';
import { api, ApiError } from '#lib/server/api.ts';
import type { GolanEvent } from '@golan/ui/types';
import type { PageServerLoad } from './$types';

type Attendee = { ticketId: string; holderName: string; tierName: string; code: string; checkedInAt?: string };
type AttendeePage = { attendees?: Attendee[]; nextPageToken?: string; total?: string; checkedIn?: string };

/** One page of the attendee list; q and status filter on the server. */
const attendees = (event: Parameters<PageServerLoad>[0], q: URLSearchParams) => api<AttendeePage>(event, `/api/v1/events/${encodeURIComponent(event.params.id)}/checkin/attendees?${q}`);

export const load: PageServerLoad = async (event) => {
	if (!(await event.locals.logtoClient.isAuthenticated())) redirect(303, `/masuk?kembali=${encodeURIComponent(event.url.pathname)}`);
	const u = event.url.searchParams;
	const q = new URLSearchParams({ pageSize: '25' });
	if (u.get('q')) q.set('query', u.get('q')!.slice(0, 80));
	if (u.get('status') === 'in' || u.get('status') === 'out') q.set('checkedIn', u.get('status')!);
	if (u.get('halaman')) q.set('pageToken', u.get('halaman')!);
	try {
		const [ev, page] = await Promise.all([
			api<{ event: GolanEvent }>(event, `/api/public/v1/events/${encodeURIComponent(event.params.id)}`).then((r) => r.event),
			attendees(event, q)
		]);
		if (ev.organizationId !== event.params.org) error(404, 'Acara tidak ditemukan');
		return {
			ev,
			people: page.attendees ?? [],
			next: page.nextPageToken ?? '',
			first: !!u.get('halaman'),
			total: Number(page.total ?? 0),
			inside: Number(page.checkedIn ?? 0),
			q: u.get('q') ?? '',
			status: u.get('status') ?? ''
		};
	} catch (e) {
		if (e instanceof ApiError && (e.status === 403 || e.status === 401)) error(403, 'Daftar peserta untuk pemilik dan petugas check-in acara.');
		if (e instanceof ApiError && e.status === 404) error(404, 'Acara tidak ditemukan');
		throw e;
	}
};
