import { error, fail } from '@sveltejs/kit';
import { api, ApiError, friendly } from '#lib/server/api.ts';
import { qrSvg } from '#lib/server/qr.ts';
import { importKey, payload } from '@golan/ui/ticketqr';
import type { Ticket } from '@golan/ui/types';
import type { Actions, PageServerLoad } from './$types';

const path = (id: string) => `/api/v1/tickets/${encodeURIComponent(id)}`;

export const load: PageServerLoad = async (event) => {
	let r: { ticket: Ticket; qrKey?: string; serverTime: string };
	try {
		r = await api(event, path(event.params.id));
	} catch (e) {
		if (e instanceof ApiError && [401, 403, 404].includes(e.status)) error(404, 'Tiket tidak ditemukan');
		throw e;
	}
	// First QR is drawn here so it shows before any JS runs; the page then
	// redraws it every 30 s from qrKey on server time.
	const { ticket: t, qrKey = '', serverTime } = r;
	const qr = qrKey ? await qrSvg(await payload(await importKey(qrKey), t.id, Date.parse(serverTime))) : '';
	return { t, qr, qrKey, serverTime };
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
