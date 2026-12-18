import { fail } from '@sveltejs/kit';
import { WEB_ORIGIN } from '$app/env/private';
import { api, friendly } from '#lib/server/api.ts';
import { countries } from '#lib/server/geo.ts';
import { mediaUrls } from '#lib/server/media.ts';
import type { Organization, Role } from '@golan/ui/types';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => {
	const { me } = await event.parent();
	const ids = [me?.avatarMediaId ?? '', me?.bannerMediaId ?? ''];
	const urls = await mediaUrls(event, ids);
	return { avatar: urls[ids[0]]?.thumb ?? urls[ids[0]]?.original ?? '', banner: urls[ids[1]]?.card ?? urls[ids[1]]?.original ?? '', countries };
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
	// The onboarding call is an upsert, so it also edits the data given at sign-up.
	data: async (event) => {
		const f = await event.request.formData();
		const get = (k: string) => String(f.get(k) ?? '').trim();
		const body = { displayName: get('displayName'), birthDate: get('birthDate'), gender: get('gender'), country: get('country'), city: get('city') };
		if (!body.birthDate || !body.gender || !body.country || !body.city) return fail(400, { error: 'Lengkapi semua isian.' });
		return run(event, '/api/v1/me/onboarding', body, 'Data diri disimpan.');
	},
	hapus: async (event) => {
		try {
			const mine = await api<{ organizations?: Organization[]; roles?: Role[] }>(event, '/api/v1/me/organizations');
			if (mine.roles?.includes('ROLE_OWNER')) return fail(400, { error: 'Kamu masih pemilik organisasi. Hubungi admin Golan untuk menutup akunmu.' });
			await api(event, '/api/v1/me', { method: 'DELETE' });
		} catch (e) {
			return fail(400, { error: friendly(e) });
		}
		await event.locals.logtoClient.signOut(WEB_ORIGIN);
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
