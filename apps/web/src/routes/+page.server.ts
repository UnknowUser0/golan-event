import { api } from '#lib/server/api.ts';
import { mediaUrls } from '#lib/server/media.ts';
import type { GolanEvent } from '#lib/types.ts';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => {
	const q = new URLSearchParams({ pageSize: '24' });
	const city = event.url.searchParams.get('kota');
	const page = event.url.searchParams.get('halaman');
	if (city) q.set('city', city);
	if (page) q.set('pageToken', page);
	const res = await api<{ events?: GolanEvent[]; nextPageToken?: string }>(event, `/api/public/v1/events?${q}`);
	const events = res.events ?? [];
	return { events, next: res.nextPageToken ?? '', city: city ?? '', covers: await mediaUrls(event, events.map((e) => e.coverMediaId)) };
};
