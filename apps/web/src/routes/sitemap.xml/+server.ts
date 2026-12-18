import { api } from '#lib/server/api.ts';
import type { GolanEvent } from '@golan/ui/types';
import type { RequestHandler } from './$types';

const esc = (s: string) => s.replace(/&/g, '&amp;').replace(/</g, '&lt;');

export const GET: RequestHandler = async (event) => {
	const base = event.url.origin;
	// shortcut: first 5 pages (~500 events) only, then upgrade to a sitemap index.
	const urls = [`${base}/`, `${base}/cari`, `${base}/bantuan`, `${base}/tentang`];
	let token = '';
	for (let i = 0; i < 5; i++) {
		const res = await api<{ events?: GolanEvent[]; nextPageToken?: string }>(event, `/api/public/v1/events?pageSize=100${token ? `&pageToken=${encodeURIComponent(token)}` : ''}`).catch(() => ({ events: [], nextPageToken: '' }));
		for (const e of res.events ?? []) urls.push(`${base}/acara/${e.id}`);
		token = res.nextPageToken ?? '';
		if (!token) break;
	}
	const body = `<?xml version="1.0" encoding="UTF-8"?>\n<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">\n${urls.map((u) => `<url><loc>${esc(u)}</loc></url>`).join('\n')}\n</urlset>\n`;
	return new Response(body, { headers: { 'content-type': 'application/xml; charset=utf-8', 'cache-control': 'public, max-age=3600' } });
};
