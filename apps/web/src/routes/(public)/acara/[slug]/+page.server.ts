import { error, fail, redirect } from '@sveltejs/kit';
import { api, ApiError, friendly } from '#lib/server/api.ts';
import { mediaUrls } from '#lib/server/media.ts';
import type { EventHit, GolanEvent, Order, Organization } from '@golan/ui/types';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => {
	let ev: GolanEvent;
	try {
		ev = (await api<{ event: GolanEvent }>(event, `/api/public/v1/events/${encodeURIComponent(event.params.slug)}`)).event;
	} catch (e) {
		if (e instanceof ApiError && e.status === 404) error(404, 'Acara tidak ditemukan');
		throw e;
	}
	if (event.params.slug !== ev.id) redirect(308, `/acara/${ev.id}${event.url.search}`);
	const ids = (ev.tiers ?? []).map((t) => `tier_ids=${encodeURIComponent(t.id)}`).join('&');
	const [org, covers, left] = await Promise.all([
		api<{ organization: Organization }>(event, `/api/public/v1/organizations/${ev.organizationId}`).then((r) => r.organization),
		mediaUrls(event, [ev.coverMediaId]),
		// Seats left is a nice-to-have: the page still sells if it fails.
		ids
			? api<{ tiers?: { tierId: string; remaining: number }[] }>(event, `/api/public/v1/availability?${ids}`)
					.then((r) => Object.fromEntries((r.tiers ?? []).map((a) => [a.tierId, a.remaining ?? 0])))
					.catch(() => ({}) as Record<string, number>)
			: ({} as Record<string, number>)
	]);
	const signedIn = await event.locals.logtoClient.isAuthenticated();
	// A failed lookup only shows the button as not saved.
	const saved = signedIn
		? await api<{ events?: unknown[] }>(event, `/api/v1/saved-events?eventId=${encodeURIComponent(ev.id)}`).then((r) => !!r.events?.length).catch(() => false)
		: false;
	return {
		ev,
		org,
		saved,
		// Streamed, and never on a war event: thousands of reloads must not
		// turn into thousands of vector queries. Failure just hides the row.
		similar:
			ev.status === 'EVENT_STATUS_PUBLISHED' && !ev.waitingRoom
				? api<{ hits?: EventHit[] }>(event, `/api/public/v1/events/${ev.id}/similar?limit=4`)
						.then(async (r) => {
							const hits = r.hits ?? [];
							return { hits, covers: await mediaUrls(event, hits.map((h) => h.coverMediaId)) };
						})
						.catch(() => ({ hits: [] as EventHit[], covers: {} as Record<string, Record<string, string>> }))
				: null,
		cover: covers[ev.coverMediaId]?.full,
		left,
		now: Date.now(),
		signedIn,
		// One key per page view: a double-tapped "Beli" returns the same order.
		buyKey: crypto.randomUUID()
	};
};

const toggleSaved = (method: 'PUT' | 'DELETE'): Actions[string] => async (event) => {
	if (!(await event.locals.logtoClient.isAuthenticated())) {
		redirect(303, `/masuk?kembali=${encodeURIComponent(event.url.pathname)}`);
	}
	const id = String((await event.request.formData()).get('eventId') ?? '');
	try {
		await api(event, `/api/v1/saved-events/${encodeURIComponent(id)}`, { method, ...(method === 'PUT' ? { body: {} } : {}) });
	} catch (e) {
		return fail(400, { saveError: friendly(e) });
	}
};

export const actions: Actions = {
	simpan: toggleSaved('PUT'),
	hapus: toggleSaved('DELETE'),
	beli: async (event) => {
		if (!(await event.locals.logtoClient.isAuthenticated())) {
			redirect(303, `/masuk?kembali=${encodeURIComponent(event.url.pathname)}`);
		}
		const f = await event.request.formData();
		let order: Order;
		try {
			order = (
				await api<{ order: Order }>(event, '/api/v1/orders', {
					method: 'POST',
					body: {
						tierId: String(f.get('tierId') ?? ''),
						quantity: Math.trunc(Number(f.get('quantity') ?? 1)),
						promoCode: String(f.get('promoCode') ?? '').trim().toUpperCase(),
						idempotencyKey: String(f.get('key') ?? '')
					}
				})
			).order;
		} catch (e) {
			return fail(400, { error: friendly(e), tierId: String(f.get('tierId') ?? '') });
		}
		redirect(303, `/pesanan/${order.id}`);
	}
};
