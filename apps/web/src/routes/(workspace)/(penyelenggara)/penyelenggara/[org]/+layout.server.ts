import { error, redirect } from '@sveltejs/kit';
import { api } from '#lib/server/api.ts';
import { mediaUrls } from '#lib/server/media.ts';
import type { Organization, Role } from '@golan/ui/types';
import type { LayoutServerLoad } from './$types';

// Who the caller is in this organization, plus its logo and banner. The sidebar,
// the header and the hero read this (page.data.orgBase); pages load their own data.
export const load: LayoutServerLoad = async (event) => {
	if (!(await event.locals.logtoClient.isAuthenticated())) redirect(303, `/masuk?kembali=${encodeURIComponent(event.url.pathname)}`);
	const mine = await api<{ organizations?: Organization[]; roles?: Role[] }>(event, '/api/v1/me/organizations');
	const i = (mine.organizations ?? []).findIndex((o) => o.id === event.params.org);
	if (i < 0) error(404, 'Organisasi tidak ditemukan');
	const org = mine.organizations![i];
	const m = await mediaUrls(event, [org.logoMediaId, org.bannerMediaId ?? '']);
	return { orgBase: { org, role: mine.roles?.[i], logo: m[org.logoMediaId]?.thumb ?? m[org.logoMediaId]?.card ?? '', banner: m[org.bannerMediaId ?? '']?.card ?? m[org.bannerMediaId ?? '']?.original ?? '' } };
};
