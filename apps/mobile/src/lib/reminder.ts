import { cancel, Schedule, sendNotification } from '@choochmeque/tauri-plugin-notifications-api';
import { allowed } from './push.ts';
import { load, save } from './store.ts';

/**
 * "Ingatkan saya" for a war: a notification the phone schedules itself, ten
 * minutes before sales open. No server involved, so it fires even if push
 * is down, and only the person who asked gets it (docs/adr/0012).
 */
export const LEAD_MS = 10 * 60_000;
const KEY = 'reminders:v1';
type Reminder = { id: number; eventId: string; at: string };

/** Notification ids are 32-bit ints; derive a stable one from the event id. */
export function idFor(eventId: string): number {
	let h = 0;
	for (const c of eventId) h = (Math.imul(h, 31) + c.charCodeAt(0)) | 0;
	return h;
}

/** When to ring for a sale opening at opensAt (server time), on the phone's clock. */
export function fireAt(opensAt: string, offsetMs: number): Date {
	return new Date(Date.parse(opensAt) - LEAD_MS - offsetMs);
}

export const active = (eventId: string) => load<Reminder[]>(KEY, []).find((r) => r.eventId === eventId && Date.parse(r.at) > Date.now());

export async function remind(ev: { id: string; title: string }, opensAt: string, offsetMs: number): Promise<'set' | 'denied' | 'too-late'> {
	const at = fireAt(opensAt, offsetMs);
	if (at.getTime() <= Date.now()) return 'too-late';
	if (!(await allowed())) return 'denied';
	const id = idFor(ev.id);
	await sendNotification({ id, title: `${ev.title} segera dibuka`, body: 'Penjualan tiket dibuka 10 menit lagi. Buka aplikasi untuk masuk antrean.', schedule: Schedule.at(at, false, true) });
	save(KEY, [...load<Reminder[]>(KEY, []).filter((r) => r.eventId !== ev.id && Date.parse(r.at) > Date.now()), { id, eventId: ev.id, at: at.toISOString() }]);
	return 'set';
}

export async function unremind(eventId: string) {
	await cancel([idFor(eventId)]);
	save(KEY, load<Reminder[]>(KEY, []).filter((r) => r.eventId !== eventId));
}
