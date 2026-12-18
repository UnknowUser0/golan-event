import { redirect } from '@sveltejs/kit';
import { api } from '#lib/server/api.ts';
import { mediaUrls } from '#lib/server/media.ts';
import type { Organization, Role } from '@golan/ui/types';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => {
	if (!(await event.locals.logtoClient.isAuthenticated())) redirect(303, `/masuk?kembali=${encodeURIComponent(event.url.pathname)}`);
	const r = await api<{ organizations?: Organization[]; roles?: Role[] }>(event, '/api/v1/me/organizations');
	const m = await mediaUrls(event, (r.organizations ?? []).flatMap((o) => [o.logoMediaId, o.bannerMediaId ?? '']));
	return {
		orgs: (r.organizations ?? []).map((o, i) => ({ ...o, role: r.roles?.[i], logo: m[o.logoMediaId]?.thumb ?? m[o.logoMediaId]?.card ?? '', banner: m[o.bannerMediaId ?? '']?.card ?? '' }))
	};
};
