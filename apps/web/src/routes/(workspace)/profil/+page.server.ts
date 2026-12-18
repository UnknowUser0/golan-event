import { fail } from '@sveltejs/kit';
import { api, friendly } from '#lib/server/api.ts';
import { mediaUrls } from '#lib/server/media.ts';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => {
	const { me } = await event.parent();
	const ids = [me?.avatarMediaId ?? '', me?.bannerMediaId ?? ''];
	const urls = await mediaUrls(event, ids);
	return { avatar: urls[ids[0]]?.thumb ?? urls[ids[0]]?.original ?? '', banner: urls[ids[1]]?.card ?? urls[ids[1]]?.original ?? '' };
};

const run = async (event: Parameters<NonNullable<Actions[string]>>[0], path: string, body: unknown, ok: string) => {
	try {
		await api(event, path, { method: 'POST', body });
		return { ok };
	} catch (e) {
		return fail(400, { error: friendly(e) });
	}
};

export const actions: Actions = {
	save: async (event) => {
		const f = await event.request.formData();
		try {
			await api(event, '/api/v1/me/profile', {
				method: 'PATCH',
				body: { displayName: String(f.get('displayName') ?? '').trim(), avatarMediaId: String(f.get('avatarMediaId') ?? ''), bannerMediaId: String(f.get('bannerMediaId') ?? '') }
			});
			return { ok: 'Profil disimpan.' };
		} catch (e) {
			return fail(400, { error: friendly(e) });
		}
	},
	sendCode: async (event) => {
		const phone = String((await event.request.formData()).get('phone') ?? '').trim();
		const r = await run(event, '/api/v1/me/phone:send', { phone }, 'Kode dikirim lewat WhatsApp. Berlaku 10 menit.');
		return 'ok' in r ? { ...r, sent: true, phone } : r;
	},
	confirmCode: async (event) => {
		const code = String((await event.request.formData()).get('code') ?? '').trim();
		return run(event, '/api/v1/me/phone:confirm', { code }, 'Nomor WhatsApp terverifikasi.');
	}
};
