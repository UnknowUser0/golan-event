import { api } from '#lib/server/api.ts';
import { tolerant } from '#lib/server/tolerant.ts';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => {
	const [kyc, hidden, batches] = await Promise.all([
		tolerant(api<{ submissions?: unknown[] }>(event, '/api/v1/admin/kyc?status=KYC_STATUS_PENDING'), {}),
		tolerant(api<{ events?: unknown[] }>(event, '/api/v1/admin/events/hidden'), {}),
		tolerant(api<{ batches?: { status: string }[] }>(event, '/api/v1/admin/payout-batches?status=BATCH_STATUS_AWAITING_APPROVAL'), {})
	]);
	return {
		kyc: kyc.submissions?.length ?? 0,
		hidden: hidden.events?.length ?? 0,
		waiting: (batches.batches ?? []).filter((b) => b.status === 'BATCH_STATUS_AWAITING_APPROVAL' || b.status === 'BATCH_STATUS_PENDING_SUBMIT').length
	};
};
