import { fail, redirect } from '@sveltejs/kit';
import { api, friendly } from '#lib/server/api.ts';
import type { Actions, PageServerLoad } from './$types';

// Only reachable while the platform has no super admin. Claiming needs a verified
// Google sign-in AND the setup code from the user-svc log (or SETUP_CODE), so
// finding the URL first is not enough to take over.
export const load: PageServerLoad = async (event) => {
	const { needed } = await api<{ needed?: boolean }>(event, '/api/public/v1/setup');
	if (!needed) redirect(303, '/');
	const { me } = await event.parent();
	return { signedIn: !!me, email: me?.email ?? '' };
};

export const actions: Actions = {
	default: async (event) => {
		const code = String((await event.request.formData()).get('setupCode') ?? '').trim();
		if (!code) return fail(400, { error: 'Isi kode penyiapan.' });
		try {
			await api(event, '/api/v1/setup/claim', { method: 'POST', body: { setupCode: code } });
		} catch (e) {
			return fail(400, { error: friendly(e) });
		}
		redirect(303, '/admin');
	}
};
