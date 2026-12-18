import { fail, redirect } from '@sveltejs/kit';
import { api, friendly } from '#lib/server/api.ts';
import { countries } from '#lib/server/geo.ts';
import { workspacesFor } from '#lib/workspaces.ts';
import type { Actions, PageServerLoad } from './$types';

// First sign-in: who you are and where you live. Becoming an organizer is not
// chosen here; it happens by creating an organization in /penyelenggara.
export const load: PageServerLoad = async (event) => {
	const { me } = await event.parent();
	if (!me) redirect(303, '/masuk?kembali=/mulai');
	if (me.onboarded) redirect(303, workspacesFor(me)[0]?.home ?? '/');
	return { suggested: me.name ?? '', countries };
};

export const actions: Actions = {
	default: async (event) => {
		const f = await event.request.formData();
		const get = (k: string) => String(f.get(k) ?? '').trim();
		const body = { displayName: get('displayName'), birthDate: get('birthDate'), gender: get('gender'), country: get('country'), city: get('city') };
		if (!body.birthDate || !body.gender || !body.country || !body.city) return fail(400, { error: 'Lengkapi semua isian.', ...body });
		try {
			await api(event, '/api/v1/me/onboarding', { method: 'POST', body });
		} catch (e) {
			return fail(400, { error: friendly(e), ...body });
		}
		redirect(303, '/dasbor');
	}
};
