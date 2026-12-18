import { error } from '@sveltejs/kit';
import { api, ApiError, formAction } from '#lib/server/api.ts';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => {
	const { orgBase } = await event.parent();
	if (orgBase.role !== 'ROLE_OWNER') error(404, 'Halaman tidak ditemukan');
	const payout = await api<{ account?: { bankCode: string; accountHolder: string; accountNumberLast4: string } }>(
		event, `/api/v1/organizations/${encodeURIComponent(event.params.org)}/payout-account`
	).then((r) => r.account ?? null).catch((e) => (e instanceof ApiError && e.status === 404 ? null : Promise.reject(e)));
	return { payout };
};

const org = (ev: { params: { org?: string } }) => encodeURIComponent(ev.params.org!);

export const actions: Actions = {
	save: formAction((f, ev) =>
		api(ev, `/api/v1/organizations/${org(ev)}`, {
			method: 'PATCH',
			body: { name: f.get('name'), description: f.get('description'), logoMediaId: f.get('logoMediaId') ?? '', bannerMediaId: f.get('bannerMediaId') ?? '', topics: f.getAll('topics'), foundedOn: f.get('foundedOn') ?? '' }
		})
	),
	submitKyc: formAction((f, ev) =>
		api(ev, `/api/v1/organizations/${org(ev)}/kyc`, { method: 'POST', body: { legalName: f.get('legalName'), documentMediaId: f.get('documentMediaId') } })
	),
	payout: formAction((f, ev) =>
		api(ev, `/api/v1/organizations/${org(ev)}/payout-account`, {
			method: 'PUT',
			body: { bankCode: f.get('bankCode'), accountNumber: f.get('accountNumber'), accountHolder: f.get('accountHolder') }
		})
	)
};
