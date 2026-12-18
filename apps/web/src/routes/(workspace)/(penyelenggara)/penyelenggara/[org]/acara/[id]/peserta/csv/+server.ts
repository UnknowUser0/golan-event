import { error } from '@sveltejs/kit';
import { api } from '#lib/server/api.ts';
import { csv } from '#lib/csv.ts';
import type { RequestHandler } from './$types';

type Page = { attendees?: { holderName: string; tierName: string; code: string; checkedInAt?: string }[]; nextPageToken?: string };

export const GET: RequestHandler = async (event) => {
	if (!(await event.locals.logtoClient.isAuthenticated())) error(401, 'Masuk dulu');
	const rows: string[][] = [['Nama', 'Tiket', 'Kode', 'Check-in']];
	let token = '';
	// shortcut: stops at 100 pages of 200 (20.000 rows); stream the response if events get bigger.
	for (let i = 0; i < 100; i++) {
		const p = await api<Page>(event, `/api/v1/events/${encodeURIComponent(event.params.id)}/checkin/attendees?pageSize=200${token ? `&pageToken=${encodeURIComponent(token)}` : ''}`);
		for (const a of p.attendees ?? []) rows.push([a.holderName, a.tierName, a.code, a.checkedInAt ?? '']);
		token = p.nextPageToken ?? '';
		if (!token) break;
	}
	return new Response(csv(rows), { headers: { 'content-type': 'text/csv; charset=utf-8', 'content-disposition': 'attachment; filename="peserta.csv"', 'cache-control': 'no-store' } });
};
