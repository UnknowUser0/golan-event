import { error } from '@sveltejs/kit';
import { api } from '#lib/server/api.ts';
import { csv } from '#lib/csv.ts';
import type { Organization, Role } from '@golan/ui/types';
import type { RequestHandler } from './$types';

type Entry = { kind: string; reference: string; account: string; amount: { idr: string }; createdAt: string };

export const GET: RequestHandler = async (event) => {
	if (!(await event.locals.logtoClient.isAuthenticated())) error(401, 'Masuk dulu');
	const id = encodeURIComponent(event.params.org);
	const mine = await api<{ organizations?: Organization[]; roles?: Role[] }>(event, '/api/v1/me/organizations');
	const i = (mine.organizations ?? []).findIndex((o) => o.id === event.params.org);
	if (i < 0 || !['ROLE_OWNER', 'ROLE_FINANCE'].includes(mine.roles?.[i] ?? '')) error(404, 'Halaman tidak ditemukan');
	const rows: string[][] = [['Waktu', 'Jenis', 'Referensi', 'Akun', 'Jumlah (Rp)']];
	let token = '';
	// shortcut: stops at 100 pages of 100 (10.000 rows); stream the response if an organizer gets bigger.
	for (let n = 0; n < 100; n++) {
		const p = await api<{ entries?: Entry[]; nextPageToken?: string }>(event, `/api/v1/organizations/${id}/ledger?pageSize=100${token ? `&pageToken=${encodeURIComponent(token)}` : ''}`);
		for (const e of p.entries ?? []) rows.push([e.createdAt, e.kind, e.reference, e.account, e.amount.idr]);
		token = p.nextPageToken ?? '';
		if (!token) break;
	}
	return new Response(csv(rows), { headers: { 'content-type': 'text/csv; charset=utf-8', 'content-disposition': 'attachment; filename="mutasi.csv"', 'cache-control': 'no-store' } });
};
