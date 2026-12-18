import { localToISO } from '@golan/ui/format';

const s = (f: FormData, k: string) => String(f.get(k) ?? '').trim();

export const timezones = [
	['Asia/Jakarta', 'WIB (Jakarta)'],
	['Asia/Makassar', 'WITA (Makassar)'],
	['Asia/Jayapura', 'WIT (Jayapura)']
] as const;

/** Event fields from the organizer form, in proto JSON. */
export function eventFromForm(f: FormData) {
	const tz = timezones.some(([z]) => z === s(f, 'timezone')) ? s(f, 'timezone') : 'Asia/Jakarta';
	const online = f.get('online') === 'on';
	return {
		title: s(f, 'title'),
		summary: s(f, 'summary'),
		description: s(f, 'description'),
		category: s(f, 'category'),
		timezone: tz,
		startsAt: s(f, 'startsAt') && localToISO(s(f, 'startsAt'), tz),
		endsAt: s(f, 'endsAt') && localToISO(s(f, 'endsAt'), tz),
		venue: online
			? { onlineUrl: s(f, 'onlineUrl') }
			: { name: s(f, 'venueName'), address: s(f, 'venueAddress'), city: s(f, 'venueCity') },
		coverMediaId: s(f, 'coverMediaId'),
		waitingRoom: f.get('waitingRoom') === 'on',
		lottery: f.get('waitingRoom') === 'on' && f.get('lottery') === 'lottery'
	};
}

/** Tier fields from the organizer form; times use the event's zone. */
export function tierFromForm(f: FormData, tz: string) {
	return {
		id: s(f, 'id') || undefined,
		name: s(f, 'name'),
		description: s(f, 'description'),
		price: { idr: String(Math.max(0, Math.trunc(Number(s(f, 'price') || 0)))) },
		quota: Math.trunc(Number(s(f, 'quota') || 0)),
		perAccountLimit: Math.trunc(Number(s(f, 'perAccountLimit') || 0)),
		saleStartsAt: s(f, 'saleStartsAt') ? localToISO(s(f, 'saleStartsAt'), tz) : undefined,
		saleEndsAt: s(f, 'saleEndsAt') ? localToISO(s(f, 'saleEndsAt'), tz) : undefined,
		sortOrder: Math.trunc(Number(s(f, 'sortOrder') || 0)),
		day: Math.trunc(Number(s(f, 'day') || 0))
	};
}
