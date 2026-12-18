import { fail } from '@sveltejs/kit';
import { ApiError, api, friendly } from '#lib/server/api.ts';
import { mediaUrls } from '#lib/server/media.ts';
import type { Organization, User } from '@golan/ui/types';
import type { Actions, PageServerLoad } from './$types';

type Kyc = { organizationId: string; organizationName: string; legalName: string; documentMediaId: string; submittedAt: string; organization?: Organization };

export const load: PageServerLoad = async (event) => {
	const q = event.url.searchParams.get('q') ?? '';
	// A role may hold one of these without the other: a 403 only empties that part.
	const part = <T>(p: Promise<T>, empty: T) => p.catch((e) => (e instanceof ApiError && e.status === 403 ? empty : Promise.reject(e)));
	const [kyc, users] = await Promise.all([
		part(api<{ submissions?: Kyc[] }>(event, '/api/v1/admin/kyc?status=KYC_STATUS_PENDING'), {}).then((r) => r.submissions ?? []),
		part(api<{ users?: User[]; nextPageToken?: string }>(event, `/api/v1/admin/users?${new URLSearchParams({ query: q, pageSize: '50' })}`), {})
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
