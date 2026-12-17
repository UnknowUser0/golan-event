import { error } from '@sveltejs/kit';
import type { LayoutServerLoad } from './$types';

// Pages hide from non-admins; the API enforces super admin on every call.
export const load: LayoutServerLoad = async (event) => {
	const { me } = await event.parent();
	if (!me?.roles?.includes('super_admin')) error(404, 'Halaman tidak ditemukan');
};
