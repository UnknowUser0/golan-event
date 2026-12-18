import { error, redirect } from '@sveltejs/kit';
import { workspaceAt } from '#lib/workspaces.ts';
import type { LayoutServerLoad } from './$types';

// Every page under (workspace) needs a signed-in person; each workspace then
// checks its own role. Hidden, not forbidden: a wrong role gets a 404.
export const load: LayoutServerLoad = async (event) => {
	// The sidebar's folded state lives in a cookie so the first paint already has it.
	const slim = event.cookies.get('ws_side') === '1';
	const { me } = await event.parent();
	if (!me) redirect(303, `/masuk?kembali=${encodeURIComponent(event.url.pathname)}`);
	if (!me.onboarded) redirect(303, '/mulai');
	const ws = workspaceAt(event.url.pathname);
	if (ws && !ws.allow(me)) error(404, 'Halaman tidak ditemukan');
	return { slim };
};
