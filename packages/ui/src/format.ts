// Formatting for Indonesian readers. Event times are shown in the event's
// own time zone, so "19.00 WIB" means the same thing to every buyer.

const rupiah = new Intl.NumberFormat('id-ID', { style: 'currency', currency: 'IDR', maximumFractionDigits: 0 });

export function formatPrice(idr: string | number | undefined): string {
	const n = Number(idr ?? 0);
	return n === 0 ? 'Gratis' : rupiah.format(n);
}

export function formatDate(iso: string, timeZone = 'Asia/Jakarta'): string {
	return new Intl.DateTimeFormat('id-ID', { dateStyle: 'full', timeZone }).format(new Date(iso));
}

export function formatTime(iso: string, timeZone = 'Asia/Jakarta'): string {
	// timeStyle can't be combined with timeZoneName (RangeError), so spell it out.
	return new Intl.DateTimeFormat('id-ID', { hour: '2-digit', minute: '2-digit', hourCycle: 'h23', timeZone, timeZoneName: 'short' }).format(new Date(iso));
}

export function formatShort(iso: string, timeZone = 'Asia/Jakarta'): string {
	return new Intl.DateTimeFormat('id-ID', { day: 'numeric', month: 'short', year: 'numeric', timeZone }).format(new Date(iso));
}

/** Lowest tier price, for "mulai Rp…" on cards. */
export function lowestPrice(tiers: { price?: { idr: string } }[]): string {
	if (!tiers.length) return '';
	const min = Math.min(...tiers.map((t) => Number(t.price?.idr ?? 0)));
	return min === 0 ? 'Gratis' : `Mulai ${rupiah.format(min)}`;
}

/**
 * Converts an <input type="datetime-local"> value, read as wall time in
 * timeZone, to an RFC 3339 instant.
 */
export function localToISO(local: string, timeZone: string): string {
	const [d, t] = local.split('T');
	const [y, m, day] = d.split('-').map(Number);
	const [h, min] = t.split(':').map(Number);
	const guess = Date.UTC(y, m - 1, day, h, min);
	// Offset of timeZone at that moment; one correction pass handles DST zones.
	const off = (at: number) => {
		const p = new Intl.DateTimeFormat('en-US', {
			timeZone, hourCycle: 'h23', year: 'numeric', month: '2-digit', day: '2-digit', hour: '2-digit', minute: '2-digit'
		}).formatToParts(new Date(at));
		const g = (k: string) => Number(p.find((x) => x.type === k)?.value);
		return Date.UTC(g('year'), g('month') - 1, g('day'), g('hour'), g('minute')) - at;
	};
	const first = guess - off(guess);
	return new Date(guess - off(first)).toISOString();
}

/** Inverse of localToISO, for filling a datetime-local input. */
export function isoToLocal(iso: string | undefined, timeZone: string): string {
	if (!iso) return '';
	const p = new Intl.DateTimeFormat('en-CA', {
		timeZone, hourCycle: 'h23', year: 'numeric', month: '2-digit', day: '2-digit', hour: '2-digit', minute: '2-digit'
	}).formatToParts(new Date(iso));
	const g = (k: string) => p.find((x) => x.type === k)?.value;
	return `${g('year')}-${g('month')}-${g('day')}T${g('hour')}:${g('minute')}`;
}

const orderLabels: Record<string, { text: string; tone: '' | 'good' | 'urgent' }> = {
	ORDER_STATUS_PENDING_PAYMENT: { text: 'Menunggu pembayaran', tone: '' },
	ORDER_STATUS_ISSUED: { text: 'Lunas, tiket terbit', tone: 'good' },
	ORDER_STATUS_EXPIRED: { text: 'Kedaluwarsa', tone: 'urgent' },
	ORDER_STATUS_CANCELLED: { text: 'Dibatalkan', tone: 'urgent' },
	ORDER_STATUS_REFUND_PENDING: { text: 'Dana sedang dikembalikan', tone: '' },
	ORDER_STATUS_REFUNDED: { text: 'Dana sudah dikembalikan', tone: '' }
};

export function orderLabel(status: string) {
	return orderLabels[status] ?? { text: status, tone: '' };
}

/** "09:41" left until deadline, measured on the server's clock. */
export function countdown(msLeft: number): string {
	const s = Math.max(0, Math.floor(msLeft / 1000));
	return `${String(Math.floor(s / 60)).padStart(2, '0')}:${String(s % 60).padStart(2, '0')}`;
}

/** "Rp 342,6 jt": for headline numbers that must fit a small card. */
export function rupiahShort(idr: string | number | undefined): string {
	const n = Number(idr ?? 0);
	const f = (v: number, u: string) => `Rp ${new Intl.NumberFormat('id-ID', { maximumFractionDigits: 1 }).format(v)} ${u}`;
	return n >= 1e9 ? f(n / 1e9, 'M') : n >= 1e6 ? f(n / 1e6, 'jt') : rupiah.format(n);
}

/** Always an amount (Rp0, not "Gratis"): for balances and totals. */
export function formatRupiah(idr: string | number | undefined): string {
	return rupiah.format(Number(idr ?? 0));
}
