import { fail } from '@sveltejs/kit';
import { api, friendly } from '#lib/server/api.ts';
import { mediaUrls } from '#lib/server/media.ts';
import type { GolanEvent } from '@golan/ui/types';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => {
	const { events = [] } = await api<{ events?: GolanEvent[] }>(event, '/api/v1/saved-events');
	return { events, covers: await mediaUrls(event, events.map((e) => e.coverMediaId)) };
};

export const actions: Actions = {
	hapus: async (event) => {
		const id = String((await event.request.formData()).get('eventId') ?? '');
		try {
			await api(event, `/api/v1/saved-events/${encodeURIComponent(id)}`, { method: 'DELETE' });
		} catch (e) {
			return fail(400, { error: friendly(e) });
		}
	}
};
