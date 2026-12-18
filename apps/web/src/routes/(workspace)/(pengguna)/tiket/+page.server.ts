import { fail, redirect } from '@sveltejs/kit';
import { api, friendly } from '#lib/server/api.ts';
import type { Ticket } from '@golan/ui/types';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => {
	if (!(await event.locals.logtoClient.isAuthenticated())) redirect(303, `/masuk?kembali=${encodeURIComponent(event.url.pathname)}`);
	const page = event.url.searchParams.get('page') ?? '';
	const q = new URLSearchParams({ pageSize: '24' });
	if (page) q.set('pageToken', page);
	const [mine, incoming] = await Promise.all([
		// Upcoming tickets come first, so the first page always holds what you need next.
		api<{ tickets?: Ticket[]; nextPageToken?: string }>(event, `/api/v1/me/tickets?${q}`),
		// Only works for a verified email; an empty list is the honest fallback.
		api<{ tickets?: Ticket[] }>(event, '/api/v1/me/transfers').catch(() => ({ tickets: [] }))
	]);
	return { tickets: mine.tickets ?? [], incoming: incoming.tickets ?? [], next: mine.nextPageToken ?? '', page };
};

export const actions: Actions = {
	accept: async (event) => {
		const id = String((await event.request.formData()).get('id') ?? '');
		try {
			await api(event, `/api/v1/tickets/${encodeURIComponent(id)}/accept`, { method: 'POST', body: {} });
		} catch (e) {
			return fail(400, { error: friendly(e) });
		}
		return { ok: 'Tiket sudah jadi milikmu.' };
	}
};
