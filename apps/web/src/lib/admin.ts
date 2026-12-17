// Small pure helpers for the admin and finance pages (tested in test/admin.test.ts).

/** "5" or "2,5" (percent, Indonesian comma allowed) → basis points; null if invalid. */
export function percentToBps(input: string): number | null {
	const t = input.trim().replace(',', '.');
	if (!/^\d{1,3}(\.\d{1,2})?$/.test(t)) return null;
	const bps = Math.round(Number(t) * 100);
	return bps <= 10_000 ? bps : null;
}

/** 250 → "2,5" for the percent input. */
export function bpsToPercent(bps: number): string {
	return String(bps / 100).replace('.', ',');
}

/**
 * Same formula as order-svc's fee.For, for the preview only: bps of the
 * total plus a flat amount per ticket, capped at the total. order-svc stays
 * the source of truth.
 */
export function feeFor(totalIdr: number, qty: number, bps: number, flatIdr: number): number {
	if (totalIdr <= 0) return 0;
	return Math.min(totalIdr, Math.floor((totalIdr * bps) / 10_000) + flatIdr * qty);
}

/** An event link (…/acara/<slug>), a slug or an id → the last path segment. */
export function eventRef(input: string): string {
	const t = input.trim();
	try {
		const u = new URL(t);
		return u.pathname.split('/').filter(Boolean).pop() ?? '';
	} catch {
		return t.replace(/^\/+|\/+$/g, '').split('/').pop() ?? '';
	}
}

/** Whole rupiah from a form field ("1.500.000" or "1500000"); null if invalid. */
export function rupiahInput(input: string): number | null {
	const t = input.trim().replace(/[.\s]/g, '').replace(/^Rp/i, '');
	return /^\d{1,13}$/.test(t) ? Number(t) : null;
}

export const withdrawalLabel: Record<string, string> = {
	WITHDRAWAL_STATUS_REQUESTED: 'Menunggu tanggal cair',
	WITHDRAWAL_STATUS_BATCHED: 'Sedang diproses',
	WITHDRAWAL_STATUS_PAID: 'Sudah ditransfer',
	WITHDRAWAL_STATUS_FAILED: 'Gagal, dana kembali',
	WITHDRAWAL_STATUS_CANCELLED: 'Dibatalkan'
};

export const batchLabel: Record<string, string> = {
	BATCH_STATUS_PENDING_SUBMIT: 'Menunggu diajukan',
	BATCH_STATUS_SUBMITTING: 'Sedang diajukan',
	BATCH_STATUS_SUBMIT_UNKNOWN: 'Perlu dicek di Midtrans',
	BATCH_STATUS_AWAITING_APPROVAL: 'Menunggu persetujuan',
	BATCH_STATUS_APPROVED: 'Disetujui',
	BATCH_STATUS_PROCESSING: 'Diproses bank',
	BATCH_STATUS_COMPLETED: 'Selesai',
	BATCH_STATUS_FAILED: 'Gagal',
	BATCH_STATUS_REJECTED: 'Ditolak'
};
