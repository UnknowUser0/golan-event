import { api, ApiError } from '#lib/server/api.ts';
import { mediaUrls } from '#lib/server/media.ts';
import type { SearchResponse } from '@golan/ui/types';
import type { PageServerLoad } from './$types';

// Indonesian query names in the address bar, API names on the wire.
const sorts: Record<string, string> = { terdekat: 'SORT_SOONEST', termurah: 'SORT_CHEAPEST' };

export const load: PageServerLoad = async (event) => {
	const p = event.url.searchParams;
	const f = {
		q: (p.get('q') ?? '').trim().slice(0, 200),
		kategori: p.get('kategori') ?? '',
		kota: p.get('kota') ?? '',
		gratis: p.get('gratis') === '1',
		urut: sorts[p.get('urut') ?? ''] ? (p.get('urut') as string) : '',
		halaman: Math.max(1, Math.min(50, Math.trunc(Number(p.get('halaman') ?? 1)) || 1))
	};
	const q = new URLSearchParams({ q: f.q, page: String(f.halaman), pageSize: '20' });
	if (f.kategori) q.set('category', f.kategori);
	if (f.kota) q.set('city', f.kota);
	if (f.gratis) q.set('freeOnly', 'true');
	if (f.urut) q.set('sort', sorts[f.urut]);
	let res: SearchResponse = { total: '0', page: 1, totalPages: 0 };
	let failed = false;
	try {
		res = await api<SearchResponse>(event, `/api/public/v1/search/events?${q}`);
	} catch (e) {
		// Search down must not take the page down: say so and keep the form.
		if (!(e instanceof ApiError)) throw e;
		failed = true;
	}
	const hits = res.hits ?? [];
	return { f, res, hits, failed, covers: await mediaUrls(event, hits.map((h) => h.coverMediaId)) };
};
