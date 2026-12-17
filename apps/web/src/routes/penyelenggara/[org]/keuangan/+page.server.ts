import { error, redirect } from '@sveltejs/kit';
import { api, formAction } from '#lib/server/api.ts';
import { rupiahInput } from '#lib/admin.ts';
import type { Money, Organization, PayoutPolicy, Role, Withdrawal } from '@golan/ui/types';
import type { Actions, PageServerLoad } from './$types';

type Overview = {
	policy?: PayoutPolicy; nextCutoffAt?: string; nextPayoutDate?: string;
	available?: Money; reserved?: Money; withdrawable?: Money; withdrawals?: Withdrawal[];
};

export const load: PageServerLoad = async (event) => {
	if (!(await event.locals.logtoClient.isAuthenticated())) redirect(303, `/masuk?kembali=${encodeURIComponent(event.url.pathname)}`);
	const id = encodeURIComponent(event.params.org);
	const mine = await api<{ organizations?: Organization[]; roles?: Role[] }>(event, '/api/v1/me/organizations');
	const i = (mine.organizations ?? []).findIndex((o) => o.id === event.params.org);
	if (i < 0 || !['ROLE_OWNER', 'ROLE_FINANCE'].includes(mine.roles?.[i] ?? '')) error(404, 'Halaman tidak ditemukan');
	const [overview, balance] = await Promise.all([
		api<Overview>(event, `/api/v1/organizations/${id}/payouts`),
		api<{ pending?: Money }>(event, `/api/v1/organizations/${id}/balance`).catch(() => null) // ledger down: page still works
	]);
	return { org: mine.organizations![i], overview, pending: balance?.pending?.idr ?? null };
};

export const actions: Actions = {
	withdraw: formAction(async (f, ev) => {
		const amount = rupiahInput(String(f.get('amount') ?? ''));
		if (!amount) throw 'Tulis jumlah dalam rupiah, misalnya 1.500.000.';
		await api(ev, `/api/v1/organizations/${encodeURIComponent(ev.params.org!)}/withdrawals`, { method: 'POST', body: { amount: { idr: String(amount) } } });
	}),
	cancel: formAction((f, ev) =>
		api(ev, `/api/v1/organizations/${encodeURIComponent(ev.params.org!)}/withdrawals/${encodeURIComponent(String(f.get('id') ?? ''))}:cancel`, {
			method: 'POST', body: {}
		})
	)
};
