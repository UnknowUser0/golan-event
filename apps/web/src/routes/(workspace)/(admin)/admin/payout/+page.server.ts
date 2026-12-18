import { api, formAction } from '#lib/server/api.ts';
import { rupiahInput } from '#lib/admin.ts';
import { timezones } from '#lib/server/forms.ts';
import type { Batch, Organization, PayoutPolicy } from '@golan/ui/types';
import type { Actions, PageServerLoad } from './$types';

const statuses = ['BATCH_STATUS_PENDING_SUBMIT', 'BATCH_STATUS_SUBMIT_UNKNOWN', 'BATCH_STATUS_AWAITING_APPROVAL', 'BATCH_STATUS_PROCESSING', 'BATCH_STATUS_COMPLETED', 'BATCH_STATUS_FAILED'];

export const load: PageServerLoad = async (event) => {
	const { me } = await event.parent();
	const status = event.url.searchParams.get('status') ?? '';
	const page = event.url.searchParams.get('page') ?? '';
	const q = new URLSearchParams({ pageSize: '50' });
	if (statuses.includes(status)) q.set('status', status);
	if (page) q.set('pageToken', page);
	const [policies, batches] = await Promise.all([
		api<{ defaultPolicy?: PayoutPolicy; overrides?: PayoutPolicy[] }>(event, '/api/v1/admin/payout-policies'),
		api<{ batches?: Batch[]; nextPageToken?: string }>(event, `/api/v1/admin/payout-batches?${q}`)
	]);
	// Organization names for the tables (public profile; ids as fallback).
	const ids = [...new Set([...(policies.overrides ?? []).map((p) => p.organizationId!), ...(batches.batches ?? []).map((b) => b.organizationId)])];
	const names: Record<string, string> = {};
	await Promise.all(
		ids.map((id) =>
			api<{ organization: Organization }>(event, `/api/public/v1/organizations/${encodeURIComponent(id)}`)
				.then((r) => (names[id] = r.organization.name))
				.catch(() => undefined)
		)
	);
	return {
		def: policies.defaultPolicy, overrides: policies.overrides ?? [], batches: batches.batches ?? [],
		next: batches.nextPageToken ?? '', page, status, names, meId: me?.id ?? '', timezones, statuses
	};
};

function policyFromForm(f: FormData): PayoutPolicy {
	const s = (k: string) => String(f.get(k) ?? '').trim();
	const min = rupiahInput(s('minWithdrawal'));
	if (min === null) throw 'Minimal penarikan harus berupa angka rupiah.';
	return {
		organizationId: s('organizationId') || undefined,
		payoutDayOfMonth: Number(s('day')),
		cutoffTime: s('cutoff'),
		timezone: s('timezone'),
		holdDaysAfterEvent: Number(s('holdDays')),
		minWithdrawalAmount: { idr: String(min) },
		shiftToNextBusinessDay: f.get('shift') === 'on'
	};
}

const batch = (f: FormData) => encodeURIComponent(String(f.get('id') ?? ''));

export const actions: Actions = {
	setPolicy: formAction((f, ev) => api(ev, '/api/v1/admin/payout-policies', { method: 'PUT', body: { policy: policyFromForm(f) } })),
	deletePolicy: formAction((f, ev) =>
		api(ev, `/api/v1/admin/payout-policies/${encodeURIComponent(String(f.get('organizationId') ?? ''))}`, { method: 'DELETE' })
	),
	submit: formAction((f, ev) => api(ev, `/api/v1/admin/payout-batches/${batch(f)}:submit`, { method: 'POST', body: {} })),
	approve: formAction((f, ev) =>
		api(ev, `/api/v1/admin/payout-batches/${batch(f)}:approve`, { method: 'POST', body: { otp: String(f.get('otp') ?? '').trim() } })
	),
	reject: formAction((f, ev) =>
		api(ev, `/api/v1/admin/payout-batches/${batch(f)}:reject`, { method: 'POST', body: { reason: String(f.get('reason') ?? '').trim() } })
	),
	resolve: formAction((f, ev) =>
		api(ev, `/api/v1/admin/payout-batches/${batch(f)}:resolve`, { method: 'POST', body: { referenceNo: String(f.get('referenceNo') ?? '').trim() } })
	)
};
