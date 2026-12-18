import { api, formAction } from '#lib/server/api.ts';
import { tolerant } from '#lib/server/tolerant.ts';
import { percentToBps, rupiahInput } from '#lib/admin.ts';
import { localToISO } from '@golan/ui/format';
import type { Money, User } from '@golan/ui/types';
import type { Actions, PageServerLoad } from './$types';

type Fee = { id: string; bps?: number; flat?: Money; effectiveFrom: string; updatedAt?: string; updatedBy?: string };

export const load: PageServerLoad = async (event) => {
	await event.parent();
	const { fee, fees = [] } = await api<{ fee: Fee; fees?: Fee[] }>(event, '/api/v1/admin/platform-fee');
	// Entries carry a user id; show the name.
	const ids = [...new Set(fees.map((f) => f.updatedBy).filter(Boolean))] as string[];
	const found = await Promise.all(ids.map((id) => tolerant(api<{ user: User }>(event, `/api/v1/admin/users/${encodeURIComponent(id)}`), null).catch(() => null)));
	const names = Object.fromEntries(ids.map((id, i) => [id, found[i]?.user?.name || found[i]?.user?.email || 'Sistem']));
	return { fee, fees, names };
};

export const actions: Actions = {
	set: formAction(async (f, ev) => {
		const bps = percentToBps(String(f.get('percent') ?? ''));
		if (bps === null) throw 'Persentase harus 0–100, paling banyak dua angka di belakang koma.';
		const flat = rupiahInput(String(f.get('flat') ?? '0') || '0');
		if (flat === null) throw 'Biaya per tiket harus berupa angka rupiah.';
		const body: Record<string, unknown> = { bps, flat: { idr: String(flat) } };
		if (f.get('when') === 'later') {
			const at = String(f.get('from') ?? '');
			if (!at) throw 'Pilih tanggal dan jam mulai berlaku.';
			// The picker is in Jakarta time, the same zone as the payout rules.
			const iso = localToISO(at, 'Asia/Jakarta');
			if (Date.parse(iso) <= Date.now()) throw 'Waktu mulai berlaku harus di masa depan.';
			if (Date.parse(iso) > Date.now() + 365 * 864e5) throw 'Paling jauh setahun ke depan.';
			body.effectiveFrom = iso;
		}
		await api(ev, '/api/v1/admin/platform-fee', { method: 'PUT', body });
	}, 'Biaya disimpan.'),
	cancel: formAction((f, ev) => api(ev, `/api/v1/admin/platform-fee/${encodeURIComponent(String(f.get('id')))}`, { method: 'DELETE' }), 'Jadwal dibatalkan.')
};
