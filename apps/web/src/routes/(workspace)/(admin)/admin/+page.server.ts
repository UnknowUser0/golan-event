import { api } from '#lib/server/api.ts';
import { tolerant } from '#lib/server/tolerant.ts';
import type { AuditEntry, Batch, GolanEvent, Money } from '@golan/ui/types';
import type { PageServerLoad } from './$types';

type Kyc = { organizationId: string; organizationName: string; submittedAt: string };
type Day = { date: string; gross?: Money; platformFee?: Money };
const n = (v?: Money) => Number(v?.idr ?? 0);

export const load: PageServerLoad = async (event) => {
	const [kyc, hidden, batches, audit, fin] = await Promise.all([
		tolerant(api<{ submissions?: Kyc[] }>(event, '/api/v1/admin/kyc?status=KYC_STATUS_PENDING'), {}),
		tolerant(api<{ events?: GolanEvent[] }>(event, '/api/v1/admin/events/hidden'), {}),
		tolerant(api<{ batches?: Batch[] }>(event, '/api/v1/admin/payout-batches?status=BATCH_STATUS_AWAITING_APPROVAL'), {}),
		tolerant(api<{ entries?: AuditEntry[] }>(event, '/api/v1/admin/audit-log?pageSize=8'), {}),
		// The fee.manage permission gates the money numbers: without it the section is left out.
		tolerant(api<{ totals?: { gross?: Money; platformFee?: Money; orders?: string; tickets?: string }; series?: Day[] }>(event, '/api/v1/admin/finance/summary?days=30'), null)
	]);
	return {
		kyc: (kyc.submissions ?? []).map((k) => ({ id: k.organizationId, name: k.organizationName, at: k.submittedAt })),
		hidden: (hidden.events ?? []).map((e) => ({ id: e.id, title: e.title, reason: e.moderationReason })),
		batches: (batches.batches ?? []).filter((b) => b.status === 'BATCH_STATUS_AWAITING_APPROVAL' || b.status === 'BATCH_STATUS_PENDING_SUBMIT')
			.map((b) => ({ id: b.id, org: b.organizationId, amount: n(b.amount), period: b.period })),
		audit: audit.entries ?? [],
		fin: fin && {
			gross: n(fin.totals?.gross), fee: n(fin.totals?.platformFee), orders: Number(fin.totals?.orders ?? 0), tickets: Number(fin.totals?.tickets ?? 0),
			series: (fin.series ?? []).slice(-14).map((d) => ({ date: d.date, gross: n(d.gross) }))
		}
	};
};
