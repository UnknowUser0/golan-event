import { error, redirect } from '@sveltejs/kit';
import { DEV_MOCK } from '$app/env/private';
import { devPages, devRole, DEV_COOKIE } from '#lib/server/mock.ts';
import type { Actions, PageServerLoad } from './$types';

// Only exists in dev mock (npm run dev:mock); a normal run answers 404.
export const load: PageServerLoad = (event) => {
	if (!DEV_MOCK) error(404, 'Halaman tidak ditemukan');
	return { role: devRole(event), pages: devPages() };
};

export const actions: Actions = {
	role: async (event) => {
		if (!DEV_MOCK) error(404, 'Halaman tidak ditemukan');
		const r = String((await event.request.formData()).get('role'));
		event.cookies.set(DEV_COOKIE, ['tamu', 'baru', 'penyelenggara', 'admin'].includes(r) ? r : 'pengguna', { path: '/', httpOnly: true, sameSite: 'lax', secure: false });
		redirect(303, '/dev');
	}
};
