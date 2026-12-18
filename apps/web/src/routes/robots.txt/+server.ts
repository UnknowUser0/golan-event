import type { RequestHandler } from './$types';

export const GET: RequestHandler = ({ url }) =>
	new Response(
		`User-agent: *\nDisallow: /dasbor\nDisallow: /admin\nDisallow: /penyelenggara\nDisallow: /pesanan\nDisallow: /tiket\nDisallow: /keranjang\nDisallow: /profil\nDisallow: /dev\nSitemap: ${url.origin}/sitemap.xml\n`,
		{ headers: { 'content-type': 'text/plain; charset=utf-8', 'cache-control': 'public, max-age=3600' } }
	);
