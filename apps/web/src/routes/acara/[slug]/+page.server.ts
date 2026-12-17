import { error } from '@sveltejs/kit';
import { api, ApiError } from '#lib/server/api.ts';
import { mediaUrls } from '#lib/server/media.ts';
import type { GolanEvent, Organization } from '#lib/types.ts';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => {
	let ev: GolanEvent;
	try {
		ev = (await api<{ event: GolanEvent }>(event, `/api/public/v1/events/${encodeURIComponent(event.params.slug)}`)).event;
	} catch (e) {
		if (e instanceof ApiError && e.status === 404) error(404, 'Acara tidak ditemukan');
		throw e;
	}
	const [org, covers] = await Promise.all([
		api<{ organization: Organization }>(event, `/api/public/v1/organizations/${ev.organizationId}`).then((r) => r.organization),
		mediaUrls(event, [ev.coverMediaId])
	]);
	return { ev, org, cover: covers[ev.coverMediaId]?.full, now: Date.now() };
};
