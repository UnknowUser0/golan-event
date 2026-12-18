import { error, redirect } from '@sveltejs/kit';
import { api } from '#lib/server/api.ts';
import type { Money, Organization, Role } from '@golan/ui/types';
import type { PageServerLoad } from './$types';

type Entry = { transactionId: string; kind: string; reference: string; account: string; amount: Money; createdAt: string };

export const load: PageServerLoad = async (event) => {
	if (!(await event.locals.logtoClient.isAuthenticated())) redirect(303, `/masuk?kembali=${encodeURIComponent(event.url.pathname)}`);
	const id = encodeURIComponent(event.params.org);
	const mine = await api<{ organizations?: Organization[]; roles?: Role[] }>(event, '/api/v1/me/organizations');
	const i = (mine.organizations ?? []).findIndex((o) => o.id === event.params.org);
	if (i < 0 || !['ROLE_OWNER', 'ROLE_FINANCE'].includes(mine.roles?.[i] ?? '')) error(404, 'Halaman tidak ditemukan');
	const token = event.url.searchParams.get('halaman');
	const q = new URLSearchParams({ pageSize: '30' });
	if (token) q.set('pageToken', token);
	const res = await api<{ entries?: Entry[]; nextPageToken?: string }>(event, `/api/v1/organizations/${id}/ledger?${q}`);
	return { org: mine.organizations![i], entries: res.entries ?? [], next: res.nextPageToken ?? '', first: !!token };
};
