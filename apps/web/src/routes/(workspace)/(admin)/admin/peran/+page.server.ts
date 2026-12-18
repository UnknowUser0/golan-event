import { api, formAction } from '#lib/server/api.ts';
import type { User } from '@golan/ui/types';
import type { Actions, PageServerLoad } from './$types';

export type Role = { id: string; name: string; description: string; system: boolean; permissions: string[]; members: number };

export const load: PageServerLoad = async (event) => {
	const q = event.url.searchParams.get('q') ?? '';
	const page = event.url.searchParams.get('page') ?? '';
	const [roles, users] = await Promise.all([
		api<{ roles?: Role[]; catalog?: { id: string; description: string }[] }>(event, '/api/v1/admin/roles'),
		api<{ users?: User[]; nextPageToken?: string }>(event, `/api/v1/admin/users?${new URLSearchParams({ query: q, pageSize: '20', ...(page ? { pageToken: page } : {}) })}`)
	]);
	return { roles: roles.roles ?? [], catalog: roles.catalog ?? [], users: users.users ?? [], next: users.nextPageToken ?? '', page, q };
};

export const actions: Actions = {
	save: formAction(async (f, event) => {
		await api(event, `/api/v1/admin/roles/${encodeURIComponent(String(f.get('id')))}`, {
			method: 'PUT',
			body: { name: String(f.get('name') ?? ''), description: String(f.get('description') ?? ''), permissions: f.getAll('perm').map(String) }
		});
	}),
	remove: formAction(async (f, event) => {
		await api(event, `/api/v1/admin/roles/${encodeURIComponent(String(f.get('id')))}`, { method: 'DELETE' });
	}),
	assign: formAction(async (f, event) => {
		await api(event, `/api/v1/admin/users/${encodeURIComponent(String(f.get('userId')))}/roles`, { method: 'PUT', body: { roles: f.getAll('role').map(String) } });
	})
};
