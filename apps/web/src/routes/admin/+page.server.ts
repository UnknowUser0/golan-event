import { error, fail } from '@sveltejs/kit';
import { api, friendly } from '#lib/server/api.ts';
import { mediaUrls } from '#lib/server/media.ts';
import type { User } from '@golan/ui/types';
import type { Actions, PageServerLoad } from './$types';

type Kyc = { organizationId: string; organizationName: string; legalName: string; documentMediaId: string; submittedAt: string };

export const load: PageServerLoad = async (event) => {
	const { me } = await event.parent();
	if (!me?.roles?.includes('super_admin')) error(404, 'Halaman tidak ditemukan');
	const q = event.url.searchParams.get('q') ?? '';
	const [kyc, users] = await Promise.all([
		api<{ submissions?: Kyc[] }>(event, '/api/v1/admin/kyc?status=KYC_STATUS_PENDING').then((r) => r.submissions ?? []),
		api<{ users?: User[]; nextPageToken?: string }>(event, `/api/v1/admin/users?${new URLSearchParams({ query: q, pageSize: '50' })}`)
	]);
	// Private documents: short-lived presigned download links.
	const docs = await mediaUrls(event, kyc.map((k) => k.documentMediaId));
	return { kyc, docs, users: users.users ?? [], q };
};

export const actions: Actions = {
	review: async (event) => {
		const f = await event.request.formData();
		try {
			await api(event, `/api/v1/admin/organizations/${encodeURIComponent(String(f.get('org')))}/kyc:review`, {
				method: 'POST',
				body: { approve: f.get('approve') === 'true', note: String(f.get('note') ?? '') }
			});
			return { ok: true };
		} catch (e) {
			return fail(400, { error: friendly(e) });
		}
	}
};
