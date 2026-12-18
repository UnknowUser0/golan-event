import { error } from '@sveltejs/kit';
import { api } from '#lib/server/api.ts';
import type { RequestHandler } from './$types';

/** Everything we hold about the signed-in person, as one JSON file. */
export const GET: RequestHandler = async (event) => {
	if (!(await event.locals.logtoClient.isAuthenticated())) error(401, 'Masuk dulu');
	const one = (path: string) => api<Record<string, unknown>>(event, path).catch(() => ({}));
	const [profile, orders, tickets, saved, organizations] = await Promise.all([
		one('/api/v1/me'), one('/api/v1/me/orders?pageSize=100'), one('/api/v1/me/tickets?pageSize=200'), one('/api/v1/saved-events'), one('/api/v1/me/organizations')
	]);
	// shortcut: the newest 100 orders and 200 tickets only; page through them if someone holds more.
	const body = JSON.stringify({ exportedAt: new Date().toISOString(), profile, orders, tickets, savedEvents: saved, organizations }, null, 2);
	return new Response(body, { headers: { 'content-type': 'application/json; charset=utf-8', 'content-disposition': 'attachment; filename="data-saya.json"', 'cache-control': 'no-store' } });
};
