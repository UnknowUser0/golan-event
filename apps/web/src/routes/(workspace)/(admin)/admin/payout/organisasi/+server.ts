import { json } from '@sveltejs/kit';
import { api } from '#lib/server/api.ts';
import { mediaUrls } from '#lib/server/media.ts';
import type { Organization } from '@golan/ui/types';
import type { RequestHandler } from './$types';

// Organizations for the picker, with their logo and banner resolved to image URLs.
// The API itself allows super admins only.
export const GET: RequestHandler = async (event) => {
	const q = new URLSearchParams({ pageSize: '24' });
	const query = event.url.searchParams.get('q')?.trim();
	const page = event.url.searchParams.get('page');
	if (query) q.set('query', query.slice(0, 80));
	if (page) q.set('pageToken', page);
	const r = await api<{ organizations?: Organization[]; nextPageToken?: string }>(event, `/api/v1/admin/organizations?${q}`);
	const orgs = r.organizations ?? [];
	const urls = await mediaUrls(event, orgs.flatMap((o) => [o.logoMediaId, o.bannerMediaId ?? '']));
	return json({
		orgs: orgs.map((o) => ({
			id: o.id, name: o.name, slug: o.slug, city: o.city ?? '', kyc: o.kycStatus,
			logo: urls[o.logoMediaId]?.thumb ?? urls[o.logoMediaId]?.original ?? '',
			banner: urls[o.bannerMediaId ?? '']?.card ?? urls[o.bannerMediaId ?? '']?.original ?? ''
		})),
		next: r.nextPageToken ?? ''
	});
};
