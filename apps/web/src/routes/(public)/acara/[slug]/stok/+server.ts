import { json } from '@sveltejs/kit';
import { api } from '#lib/server/api.ts';
import type { RequestHandler } from './$types';

// Seats left per tier, for the detail page's slow refresh. Same call the page load makes.
export const GET: RequestHandler = async (event) => {
	const ids = event.url.searchParams.getAll('tier_ids').slice(0, 20).map((t) => `tier_ids=${encodeURIComponent(t)}`).join('&');
	if (!ids) return json({});
	const r = await api<{ tiers?: { tierId: string; remaining: number }[] }>(event, `/api/public/v1/availability?${ids}`).catch(() => ({ tiers: [] }));
	return json(Object.fromEntries((r.tiers ?? []).map((a) => [a.tierId, a.remaining ?? 0])));
};
