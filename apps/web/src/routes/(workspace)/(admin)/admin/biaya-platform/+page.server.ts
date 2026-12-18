import { api, formAction } from '#lib/server/api.ts';
import { percentToBps, rupiahInput } from '#lib/admin.ts';
import type { Money } from '@golan/ui/types';
import type { Actions, PageServerLoad } from './$types';

type Fee = { bps?: number; flat?: Money; updatedAt?: string; updatedBy?: string };

export const load: PageServerLoad = async (event) => {
	await event.parent();
	const { fee } = await api<{ fee: Fee }>(event, '/api/v1/admin/platform-fee');
	return { fee };
};

export const actions: Actions = {
	set: formAction(async (f, ev) => {
		const bps = percentToBps(String(f.get('percent') ?? ''));
		if (bps === null) throw 'Persentase harus 0–100, paling banyak dua angka di belakang koma.';
		const flat = rupiahInput(String(f.get('flat') ?? '0') || '0');
		if (flat === null) throw 'Biaya per tiket harus berupa angka rupiah.';
		await api(ev, '/api/v1/admin/platform-fee', { method: 'PUT', body: { bps, flat: { idr: String(flat) } } });
	}, 'Biaya baru berlaku untuk pesanan berikutnya (paling lambat 30 detik).')
};
