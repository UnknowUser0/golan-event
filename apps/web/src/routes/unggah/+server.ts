import { error, json } from '@sveltejs/kit';
import { api, ApiError } from '#lib/server/api.ts';
import type { Media } from '@golan/ui/types';
import type { RequestHandler } from './$types';

const purposes = { gambar: 'PURPOSE_PUBLIC_IMAGE', dokumen: 'PURPOSE_PRIVATE_DOCUMENT' } as const;

// Form-encoded on purpose: SvelteKit's CSRF check (Origin must match)
// applies to form content types, so another site can't start uploads here.
export const POST: RequestHandler = async (event) => {
	const f = await event.request.formData();
	const purpose = purposes[String(f.get('purpose')) as keyof typeof purposes];
	if (!purpose) error(400, 'purpose tidak dikenal');
	try {
		const r = await api<{ media: Media; uploadUrl: string }>(event, '/api/v1/media/uploads', {
			method: 'POST',
			body: { purpose, contentType: String(f.get('contentType')), sizeBytes: String(f.get('size')) }
		});
		return json({ id: r.media.id, uploadUrl: r.uploadUrl });
	} catch (e) {
		if (e instanceof ApiError) error(e.status, e.message);
		throw e;
	}
};
