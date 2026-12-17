import { error, json } from '@sveltejs/kit';
import { api, ApiError } from '#lib/server/api.ts';
import type { Media } from '@golan/ui/types';
import type { RequestHandler } from './$types';

const wrap = async (f: () => Promise<{ media: Media }>) => {
	try {
		const { media } = await f();
		return json({ status: media.status, urls: media.urls ?? {} });
	} catch (e) {
		if (e instanceof ApiError) error(e.status, e.message);
		throw e;
	}
};

/** Upload finished: start the virus scan. */
export const POST: RequestHandler = (event) =>
	wrap(() => api(event, `/api/v1/media/${encodeURIComponent(event.params.id)}:complete`, { method: 'POST', body: {} }));

/** Scan status, polled by the uploader. */
export const GET: RequestHandler = (event) => wrap(() => api(event, `/api/public/v1/media/${encodeURIComponent(event.params.id)}`));
