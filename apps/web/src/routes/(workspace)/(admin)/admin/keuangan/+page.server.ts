import { api } from '#lib/server/api.ts';
import { tolerant } from '#lib/server/tolerant.ts';
import type { Batch, Money, Organization } from '@golan/ui/types';
import type { PageServerLoad } from './$types';

type Totals = { gross?: Money; platformFee?: Money; orders?: string; tickets?: string; refunded?: Money; refunds?: string; unpaid?: string };
type Day = { date: string; gross?: Money; platformFee?: Money; orders?: string };
type Top = { id: string; name: string; gross?: Money; platformFee?: Money; tickets?: string };
type Summary = { days: number; totals: Totals; previous: Totals; series?: Day[]; topEvents?: Top[]; topOrganizations?: Top[]; lifetimeFee?: Money };

const PERIODS = [7, 30, 90, 365];
const n = (v?: string | Money) => Number(typeof v === 'object' ? (v?.idr ?? 0) : (v ?? 0));
const totals = (t: Totals = {}) => ({ gross: n(t.gross), fee: n(t.platformFee), orders: n(t.orders), tickets: n(t.tickets), refunded: n(t.refunded), refunds: n(t.refunds), unpaid: n(t.unpaid) });

export const load: PageServerLoad = async (event) => {
	await event.parent();
	const asked = Number(event.url.searchParams.get('hari'));
	const days = PERIODS.includes(asked) ? asked : 30;
	const [s, awaiting, processing] = await Promise.all([
		api<Summary>(event, `/api/v1/admin/finance/summary?days=${days}`),
		// Payout batches the platform still owes or has in flight (payout.manage may be missing: shown empty then).
		tolerant(api<{ batches?: Batch[] }>(event, '/api/v1/admin/payout-batches?status=BATCH_STATUS_AWAITING_APPROVAL&pageSize=50'), {}),
		tolerant(api<{ batches?: Batch[] }>(event, '/api/v1/admin/payout-batches?status=BATCH_STATUS_PROCESSING&pageSize=50'), {})
	]);
	// Only ids and numbers come back for organizations; names come from the public profile.
	const orgs = s.topOrganizations ?? [];
	const names = Object.fromEntries(await Promise.all(orgs.map((o) =>
		api<{ organization: Organization }>(event, `/api/public/v1/organizations/${encodeURIComponent(o.id)}`).then((r) => [o.id, r.organization.name] as const).catch(() => [o.id, 'Organisasi'] as const)
	)));
	const inFlight = [...(awaiting.batches ?? []), ...(processing.batches ?? [])];
	return {
		days, periods: PERIODS,
		now: totals(s.totals), before: totals(s.previous),
		series: (s.series ?? []).map((d) => ({ date: d.date, gross: n(d.gross), fee: n(d.platformFee), orders: n(d.orders) })),
		events: (s.topEvents ?? []).map((t) => ({ id: t.id, name: t.name, gross: n(t.gross), fee: n(t.platformFee), tickets: n(t.tickets) })),
		orgs: orgs.map((t) => ({ id: t.id, name: names[t.id], gross: n(t.gross), fee: n(t.platformFee), tickets: n(t.tickets) })),
		lifetime: n(s.lifetimeFee),
		payouts: { count: inFlight.length, amount: inFlight.reduce((a, b) => a + n(b.amount), 0) }
	};
};
