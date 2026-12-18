import { api, formAction } from '#lib/server/api.ts';
import { mediaUrls } from '#lib/server/media.ts';
import type { Organization } from '@golan/ui/types';
import type { Actions, PageServerLoad } from './$types';

type Kyc = { organizationId: string; organizationName: string; legalName: string; documentMediaId: string; submittedAt: string; organization?: Organization };

export const load: PageServerLoad = async (event) => {
	const kyc = (await api<{ submissions?: Kyc[] }>(event, '/api/v1/admin/kyc?status=KYC_STATUS_PENDING')).submissions ?? [];
	// Private documents get short-lived presigned download links; logo and banner let the reviewer see what the public would.
	const [docs, pics] = await Promise.all([
		mediaUrls(event, kyc.map((k) => k.documentMediaId)),
		mediaUrls(event, kyc.flatMap((k) => [k.organization?.logoMediaId ?? '', k.organization?.bannerMediaId ?? '']))
	]);
	return { kyc, docs, pics };
};

export const actions: Actions = {
	review: formAction(async (f, event) => {
		const approve = f.get('approve') === 'true';
		await api(event, `/api/v1/admin/organizations/${encodeURIComponent(String(f.get('org')))}/kyc:review`, {
			method: 'POST',
			body: { approve, note: String(f.get('note') ?? '') }
		});
	}, 'Keputusan disimpan.')
};
