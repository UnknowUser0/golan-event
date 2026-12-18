import { fail, redirect } from '@sveltejs/kit';
import { api, formAction, friendly } from '#lib/server/api.ts';
import type { Actions, PageServerLoad } from './$types';

export type Role = { id: string; name: string; description: string; system: boolean; permissions: string[]; members: number };

export const load: PageServerLoad = async (event) => {
	const { roles, catalog } = await api<{ roles?: Role[]; catalog?: { id: string; description: string }[] }>(event, '/api/v1/admin/roles').then((r) => ({ roles: r.roles ?? [], catalog: r.catalog ?? [] }));
	// ?peran=<id> opens one role, ?peran=baru the empty form; the first role is the default.
	const pick = event.url.searchParams.get('peran') ?? '';
	const selected = pick === 'baru' ? 'baru' : (roles.find((r) => r.id === pick) ?? roles[0])?.id ?? 'baru';
	return { roles, catalog, selected };
};

export const actions: Actions = {
	save: async (event) => {
		const f = await event.request.formData();
		const id = String(f.get('id') ?? '');
		try {
			await api(event, `/api/v1/admin/roles/${encodeURIComponent(id)}`, {
				method: 'PUT',
				body: { name: String(f.get('name') ?? ''), description: String(f.get('description') ?? ''), permissions: f.getAll('perm').map(String) }
			});
		} catch (e) {
			return fail(400, { error: friendly(e) });
		}
		// A new role opens in the editor under its own address.
		if (event.url.searchParams.get('peran') === 'baru') redirect(303, `?peran=${encodeURIComponent(id)}`);
		return { ok: true };
	},
	remove: formAction(async (f, event) => {
		await api(event, `/api/v1/admin/roles/${encodeURIComponent(String(f.get('id')))}`, { method: 'DELETE' });
	})
};
