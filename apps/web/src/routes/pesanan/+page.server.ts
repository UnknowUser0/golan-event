import { redirect } from '@sveltejs/kit';
import { api } from '#lib/server/api.ts';
import type { Order } from '@golan/ui/types';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => {
	if (!(await event.locals.logtoClient.isAuthenticated())) redirect(303, `/masuk?kembali=${encodeURIComponent(event.url.pathname)}`);
	const { orders = [] } = await api<{ orders?: Order[] }>(event, '/api/v1/me/orders');
	return { orders };
};
