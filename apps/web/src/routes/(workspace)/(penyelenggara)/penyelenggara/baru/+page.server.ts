import { fail, redirect } from '@sveltejs/kit';
import { api, friendly } from '#lib/server/api.ts';
import { countries } from '#lib/server/geo.ts';
import type { Organization } from '@golan/ui/types';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = () => ({ countries });

const FIELDS = ['name', 'slug', 'description', 'orgType', 'legalName', 'country', 'city', 'address', 'postalCode', 'contactEmail', 'contactPhone', 'picName', 'foundedOn', 'documentMediaId'];

// Creating an organization is also the application to be verified: an admin
// reviews it before the organization can create events.
export const actions: Actions = {
	default: async (event) => {
		const f = await event.request.formData();
		const body: Record<string, string> = Object.fromEntries(FIELDS.map((k) => [k, String(f.get(k) ?? '').trim()]));
		const topics = f.getAll('topics').map(String);
		if (!body.documentMediaId) return fail(400, { error: 'Unggah dokumen legalitas atau identitas.', values: body, topics });
		let id: string;
		try {
			id = (await api<{ organization: Organization }>(event, '/api/v1/organizations', { method: 'POST', body: { ...body, topics } })).organization.id;
		} catch (e) {
			return fail(400, { error: friendly(e), values: body, topics });
		}
		redirect(303, `/penyelenggara/${id}`);
	}
};
