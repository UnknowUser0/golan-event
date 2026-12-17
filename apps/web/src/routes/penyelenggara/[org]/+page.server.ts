import { error, fail, redirect } from '@sveltejs/kit';
import { api, ApiError, friendly } from '#lib/server/api.ts';
import type { GolanEvent, Member, Organization, Role } from '@golan/ui/types';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => {
	if (!(await event.locals.logtoClient.isAuthenticated())) redirect(303, `/masuk?kembali=${encodeURIComponent(event.url.pathname)}`);
	const id = encodeURIComponent(event.params.org);
	const mine = await api<{ organizations?: Organization[]; roles?: Role[] }>(event, '/api/v1/me/organizations');
	const i = (mine.organizations ?? []).findIndex((o) => o.id === event.params.org);
	if (i < 0) error(404, 'Organisasi tidak ditemukan');
	const role = mine.roles?.[i];
	const [members, events] = await Promise.all([
		api<{ members?: Member[] }>(event, `/api/v1/organizations/${id}/members`).then((r) => r.members ?? []),
		api<{ events?: GolanEvent[] }>(event, `/api/v1/organizations/${id}/events`).then((r) => r.events ?? [])
	]);
	let payout = null;
	let balance = null;
	if (role === 'ROLE_OWNER' || role === 'ROLE_FINANCE') {
		balance = await api<{ pending?: { idr: string }; available?: { idr: string }; paidOut?: { idr: string } }>(
			event, `/api/v1/organizations/${id}/balance`
		).catch(() => null); // the dashboard still loads if the ledger is down
		payout = await api<{ account?: { bankCode: string; accountHolder: string; accountNumberLast4: string } }>(
			event, `/api/v1/organizations/${id}/payout-account`
		).then((r) => r.account ?? null).catch((e) => (e instanceof ApiError && e.status === 404 ? null : Promise.reject(e)));
	}
	return { org: mine.organizations![i], role, members, events, payout, balance };
};

const act = (fn: (f: FormData, org: string, event: Parameters<Actions[string]>[0]) => Promise<unknown>) =>
	(async (event) => {
		const f = await event.request.formData();
		try {
			await fn(f, encodeURIComponent(event.params.org!), event);
			return { ok: true };
		} catch (e) {
			return fail(400, { error: friendly(e) });
		}
	}) satisfies Actions[string];

export const actions: Actions = {
	addMember: act((f, org, ev) =>
		api(ev, `/api/v1/organizations/${org}/members`, { method: 'POST', body: { email: f.get('email'), role: f.get('role') } })
	),
	removeMember: act((f, org, ev) =>
		api(ev, `/api/v1/organizations/${org}/members/${encodeURIComponent(String(f.get('userId')))}`, { method: 'DELETE' })
	),
	submitKyc: act((f, org, ev) =>
		api(ev, `/api/v1/organizations/${org}/kyc`, { method: 'POST', body: { legalName: f.get('legalName'), documentMediaId: f.get('documentMediaId') } })
	),
	payout: act((f, org, ev) =>
		api(ev, `/api/v1/organizations/${org}/payout-account`, {
			method: 'PUT',
			body: { bankCode: f.get('bankCode'), accountNumber: f.get('accountNumber'), accountHolder: f.get('accountHolder') }
		})
	)
};
