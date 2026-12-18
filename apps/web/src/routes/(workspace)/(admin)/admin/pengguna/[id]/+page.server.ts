import { ApiError, api, formAction } from '#lib/server/api.ts';
import type { AuditEntry, Organization, Role, User } from '@golan/ui/types';
import type { Actions, PageServerLoad } from './$types';

// Each part needs its own permission: a 403 only hides that part of the page.
const part = <T>(p: Promise<T>, empty: T) => p.catch((e) => (e instanceof ApiError && e.status === 403 ? empty : Promise.reject(e)));

export const load: PageServerLoad = async (event) => {
	const id = encodeURIComponent(event.params.id);
	const [u, roles, audit, orgs] = await Promise.all([
		api<{ user: User }>(event, `/api/v1/admin/users/${id}`),
		part(api<{ roles?: { id: string; name: string; description: string }[] }>(event, '/api/v1/admin/roles'), null),
		part(api<{ entries?: AuditEntry[] }>(event, `/api/v1/admin/audit-log?${new URLSearchParams({ targetId: event.params.id, pageSize: '10' })}`), null),
		part(api<{ organizations?: Organization[]; roles?: Role[] }>(event, `/api/v1/admin/users/${id}/organizations`), null)
	]);
	return { u: u.user, roles: roles?.roles ?? null, audit: audit?.entries ?? null, orgs: orgs ? (orgs.organizations ?? []).map((o, i) => ({ id: o.id, name: o.name, role: orgs.roles?.[i] ?? '' })) : null };
};

export const actions: Actions = {
	roles: formAction(async (f, event) => {
		await api(event, `/api/v1/admin/users/${encodeURIComponent(String(event.params.id))}/roles`, { method: 'PUT', body: { roles: f.getAll('role').map(String) } });
	}, 'Peran disimpan.')
};
