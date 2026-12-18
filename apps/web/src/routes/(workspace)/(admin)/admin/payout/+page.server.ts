import { api, formAction } from '#lib/server/api.ts';
import { rupiahInput } from '#lib/admin.ts';
import { mediaUrls } from '#lib/server/media.ts';
import { tolerant } from '#lib/server/tolerant.ts';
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
	const open = (s: string) => tolerant(api<{ batches?: Batch[] }>(event, `/api/v1/admin/payout-batches?status=${s}&pageSize=50`), {}).then((r) => r.batches ?? []);
	const [policies, batches, toSubmit, toApprove, running] = await Promise.all([
		api<{ defaultPolicy?: PayoutPolicy; overrides?: PayoutPolicy[] }>(event, '/api/v1/admin/payout-policies'),
		api<{ batches?: Batch[]; nextPageToken?: string }>(event, `/api/v1/admin/payout-batches?${q}`),
		open('BATCH_STATUS_PENDING_SUBMIT'), open('BATCH_STATUS_AWAITING_APPROVAL'), open('BATCH_STATUS_PROCESSING')
	]);
	const sum = (l: Batch[]) => ({ count: l.length, amount: l.reduce((a, b) => a + Number(b.amount?.idr ?? 0), 0) });
	// Organization names for the tables (public profile; ids as fallback).
	const ids = [...new Set([...(policies.overrides ?? []).map((p) => p.organizationId!), ...(batches.batches ?? []).map((b) => b.organizationId)])];
	const orgs: Record<string, { name: string; logoMediaId: string }> = {};
	await Promise.all(
		ids.map((id) =>
			api<{ organization: Organization }>(event, `/api/public/v1/organizations/${encodeURIComponent(id)}`)
				.then((r) => (orgs[id] = { name: r.organization.name, logoMediaId: r.organization.logoMediaId }))
				.catch(() => undefined)
		)
	);
	const pics = await mediaUrls(event, Object.values(orgs).map((o) => o.logoMediaId));
	const names = Object.fromEntries(Object.entries(orgs).map(([id, o]) => [id, o.name]));
	const logos = Object.fromEntries(Object.entries(orgs).map(([id, o]) => [id, pics[o.logoMediaId]?.thumb ?? pics[o.logoMediaId]?.original ?? '']));
	return {
		def: policies.defaultPolicy, overrides: policies.overrides ?? [], batches: batches.batches ?? [],
		next: batches.nextPageToken ?? '', page, status, names, logos, summary: { toSubmit: sum(toSubmit), toApprove: sum(toApprove), running: sum(running) }, meId: me?.id ?? '', timezones, statuses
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
	setPolicy: formAction((f, ev) => api(ev, '/api/v1/admin/payout-policies', { method: 'PUT', body: { policy: policyFromForm(f) } }), 'Aturan disimpan.'),
	deletePolicy: formAction((f, ev) =>
		api(ev, `/api/v1/admin/payout-policies/${encodeURIComponent(String(f.get('organizationId') ?? ''))}`, { method: 'DELETE' }),
		'Kembali ke aturan bawaan.'
	),
	submit: formAction((f, ev) => api(ev, `/api/v1/admin/payout-batches/${batch(f)}:submit`, { method: 'POST', body: {} }), 'Batch diajukan ke Midtrans.'),
	approve: formAction((f, ev) =>
		api(ev, `/api/v1/admin/payout-batches/${batch(f)}:approve`, { method: 'POST', body: { otp: String(f.get('otp') ?? '').trim() } }),
		'Batch disetujui.'
	),
	reject: formAction((f, ev) =>
		api(ev, `/api/v1/admin/payout-batches/${batch(f)}:reject`, { method: 'POST', body: { reason: String(f.get('reason') ?? '').trim() } }),
		'Batch ditolak.'
	),
	resolve: formAction((f, ev) =>
		api(ev, `/api/v1/admin/payout-batches/${batch(f)}:resolve`, { method: 'POST', body: { referenceNo: String(f.get('referenceNo') ?? '').trim() } }),
		'Batch diselesaikan.'
	)
};
