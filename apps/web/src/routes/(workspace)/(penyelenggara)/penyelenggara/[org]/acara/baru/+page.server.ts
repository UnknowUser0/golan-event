import { fail, redirect } from '@sveltejs/kit';
import { api, friendly } from '#lib/server/api.ts';
import { eventFromForm } from '#lib/server/forms.ts';
import type { GolanEvent } from '@golan/ui/types';
import type { Actions } from './$types';

export const actions: Actions = {
	default: async (event) => {
		const ev = eventFromForm(await event.request.formData());
		let id: string;
		try {
			const org = encodeURIComponent(event.params.org);
			id = (await api<{ event: GolanEvent }>(event, `/api/v1/organizations/${org}/events`, { method: 'POST', body: { event: ev } })).event.id;
		} catch (e) {
			return fail(400, { error: friendly(e), ev });
		}
		redirect(303, `/penyelenggara/${event.params.org}/acara/${id}`);
	}
};
