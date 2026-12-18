import { error, fail, redirect } from '@sveltejs/kit';
import { api, friendly } from '#lib/server/api.ts';
import type { Member, Organization, Role } from '@golan/ui/types';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => {
	if (!(await event.locals.logtoClient.isAuthenticated())) redirect(303, `/masuk?kembali=${encodeURIComponent(event.url.pathname)}`);
	const id = encodeURIComponent(event.params.org);
	const mine = await api<{ organizations?: Organization[]; roles?: Role[] }>(event, '/api/v1/me/organizations');
	const i = (mine.organizations ?? []).findIndex((o) => o.id === event.params.org);
	if (i < 0) error(404, 'Organisasi tidak ditemukan');
	const members = await api<{ members?: Member[] }>(event, `/api/v1/organizations/${id}/members`).then((r) => r.members ?? []);
	return { org: mine.organizations![i], role: mine.roles?.[i], members };
};

const act = (fn: (f: FormData, org: string, event: Parameters<Actions[string]>[0]) => Promise<unknown>) =>
	(async (event) => {
		const f = await event.request.formData();
		try {
			await fn(f, encodeURIComponent(event.params.org!), event);
			return { ok: true };
		} catch (e) {
			return fail(400, { error: friendly(e) });
		}
	}) satisfies Actions[string];

export const actions: Actions = {
	addMember: act((f, org, ev) => api(ev, `/api/v1/organizations/${org}/members`, { method: 'POST', body: { email: f.get('email'), role: f.get('role') } })),
	removeMember: act((f, org, ev) => api(ev, `/api/v1/organizations/${org}/members/${encodeURIComponent(String(f.get('userId')))}`, { method: 'DELETE' }))
};
