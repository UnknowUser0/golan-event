import { api, formAction } from '#lib/server/api.ts';
import { mediaUrls } from '#lib/server/media.ts';
import type { Partner } from '@golan/ui/types';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => {
	await event.parent();
	const { partners = [] } = await api<{ partners?: Partner[] }>(event, '/api/public/v1/partners');
	const logos = await mediaUrls(event, partners.map((p) => p.logoMediaId));
	return { partners, logos };
};

const body = (f: FormData) => ({ name: f.get('name'), logoMediaId: f.get('logoMediaId') ?? '', websiteUrl: f.get('websiteUrl') ?? '' });

export const actions: Actions = {
	create: formAction((f, ev) => api(ev, '/api/v1/admin/partners', { method: 'POST', body: body(f) }), 'Mitra ditambahkan.'),
	update: formAction((f, ev) => api(ev, `/api/v1/admin/partners/${encodeURIComponent(String(f.get('id')))}`, { method: 'PATCH', body: body(f) }), 'Mitra disimpan.'),
	remove: formAction((f, ev) => api(ev, `/api/v1/admin/partners/${encodeURIComponent(String(f.get('id')))}`, { method: 'DELETE' }), 'Mitra dihapus.')
};
