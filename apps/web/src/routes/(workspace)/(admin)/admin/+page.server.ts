import { api } from '#lib/server/api.ts';
import { tolerant } from '#lib/server/tolerant.ts';
import { lastDays } from '#lib/series.ts';
import type { AuditEntry } from '@golan/ui/types';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => {
	const [kyc, hidden, batches, audit] = await Promise.all([
		tolerant(api<{ submissions?: unknown[] }>(event, '/api/v1/admin/kyc?status=KYC_STATUS_PENDING'), {}),
		tolerant(api<{ events?: unknown[] }>(event, '/api/v1/admin/events/hidden'), {}),
		tolerant(api<{ batches?: { status: string }[] }>(event, '/api/v1/admin/payout-batches?status=BATCH_STATUS_AWAITING_APPROVAL'), {}),
		tolerant(api<{ entries?: AuditEntry[] }>(event, '/api/v1/admin/audit-log?pageSize=100'), {})
	]);
	const entries = audit.entries ?? [];
	const perService = new Map<string, number>();
	for (const e of entries) perService.set(e.service, (perService.get(e.service) ?? 0) + 1);
	return {
		activity: lastDays(entries.map((e) => ({ at: e.at, v: 1 })), 14),
		perService: [...perService].map(([label, value]) => ({ label, value })).sort((a, b) => b.value - a.value),
		entries: entries.length,
		kyc: kyc.submissions?.length ?? 0,
		hidden: hidden.events?.length ?? 0,
		waiting: (batches.batches ?? []).filter((b) => b.status === 'BATCH_STATUS_AWAITING_APPROVAL' || b.status === 'BATCH_STATUS_PENDING_SUBMIT').length
	};
};
