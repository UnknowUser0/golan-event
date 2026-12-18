import { error } from '@sveltejs/kit';
import { api, ApiError } from '#lib/server/api.ts';
import { mediaUrls } from '#lib/server/media.ts';
import type { Organization, SearchResponse } from '@golan/ui/types';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => {
	const id = encodeURIComponent(event.params.id);
	let org: Organization;
	try {
		org = (await api<{ organization: Organization }>(event, `/api/public/v1/organizations/${id}`)).organization;
	} catch (e) {
		if (e instanceof ApiError && e.status === 404) error(404, 'Penyelenggara tidak ditemukan');
		throw e;
	}
	// Events are optional: a search outage still shows who the organizer is.
	const res = await api<SearchResponse>(event, `/api/public/v1/search/events?organizationId=${id}&pageSize=24&page=1`).catch(() => ({ hits: [] }) as Partial<SearchResponse>);
	const hits = res.hits ?? [];
	const media = await mediaUrls(event, [org.logoMediaId, org.bannerMediaId ?? '', ...hits.map((h) => h.coverMediaId)]);
	return { org, hits, covers: media, logo: media[org.logoMediaId]?.card ?? '', banner: media[org.bannerMediaId ?? '']?.card ?? media[org.bannerMediaId ?? '']?.original ?? '' };
};
