import { error, fail } from '@sveltejs/kit';
import { api, ApiError, friendly } from '#lib/server/api.ts';
import { qrSvg } from '#lib/server/qr.ts';
import type { Ticket } from '#lib/types.ts';
import type { Actions, PageServerLoad } from './$types';

const path = (id: string) => `/api/v1/tickets/${encodeURIComponent(id)}`;

export const load: PageServerLoad = async (event) => {
	let t: Ticket;
	try {
		t = (await api<{ ticket: Ticket }>(event, path(event.params.id))).ticket;
	} catch (e) {
		if (e instanceof ApiError && [401, 403, 404].includes(e.status)) error(404, 'Tiket tidak ditemukan');
		throw e;
	}
	// ponytail: static QR of the ticket code — Phase 4 swaps in the rotating
	// QR (signed, ~30s) so a screenshot stops working.
	return { t, qr: t.status === 'TICKET_STATUS_VALID' ? await qrSvg(t.code) : '' };
};

export const actions: Actions = {
	transfer: async (event) => {
		const email = String((await event.request.formData()).get('email') ?? '').trim();
		try {
			await api(event, `${path(event.params.id)}/transfer`, { method: 'POST', body: { recipientEmail: email } });
		} catch (e) {
			return fail(400, { error: friendly(e), email });
		}
		return { ok: `Tiket dikirim ke ${email}. Dia perlu masuk dengan email itu lalu menerimanya.` };
	},
	cancelTransfer: async (event) => {
		try {
			await api(event, `${path(event.params.id)}/transfer/cancel`, { method: 'POST', body: {} });
		} catch (e) {
			return fail(400, { error: friendly(e) });
		}
		return { ok: 'Pengiriman dibatalkan. Tiket kembali ke kamu.' };
	}
};
