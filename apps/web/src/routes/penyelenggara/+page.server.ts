import { fail, redirect } from '@sveltejs/kit';
import { api, friendly } from '#lib/server/api.ts';
import type { Organization, Role } from '@golan/ui/types';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => {
	if (!(await event.locals.logtoClient.isAuthenticated())) redirect(303, `/masuk?kembali=${encodeURIComponent(event.url.pathname)}`);
	const r = await api<{ organizations?: Organization[]; roles?: Role[] }>(event, '/api/v1/me/organizations');
	return { orgs: (r.organizations ?? []).map((o, i) => ({ ...o, role: r.roles?.[i] })) };
};

export const actions: Actions = {
	create: async (event) => {
		const f = await event.request.formData();
		const body = { name: String(f.get('name') ?? ''), slug: String(f.get('slug') ?? ''), description: String(f.get('description') ?? '') };
		let id: string;
		try {
			id = (await api<{ organization: Organization }>(event, '/api/v1/organizations', { method: 'POST', body })).organization.id;
		} catch (e) {
			return fail(400, { error: friendly(e), ...body });
		}
		redirect(303, `/penyelenggara/${id}`);
	}
};
