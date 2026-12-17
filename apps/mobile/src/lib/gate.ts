import type { ScanResponse, ScanResult } from '@golan/ui/types';
import { check, importKey, parse } from '@golan/ui/ticketqr';
import { api, offline } from './api.ts';
import { clear, load, save } from './store.ts';

/**
 * The check-in gate on a staff phone (spec §11, ADR 0009). Online, every
 * scan goes to checkin-svc, which is atomic across gates. When the network
 * is gone, the phone decides from the manifest it downloaded and queues the
 * scan for SyncScans; the earliest upload wins and later ones come back as
 * duplicates for staff to follow up.
 */
export type ManifestTicket = { ticketId: string; qrKey: string; holderName: string; tierName: string; code: string; checkedInAt?: string };
export type Manifest = { eventId: string; tickets: ManifestTicket[]; offsetMs: number; savedAt: number };
export type Pending = { ticketId: string; scannedAt: string };
export type Outcome = ScanResponse & { offline: boolean };

const mKey = (e: string) => `gate:manifest:${e}`;
const pKey = (e: string) => `gate:pending:${e}`;

export const manifest = (eventId: string) => load<Manifest | null>(mKey(eventId), null);
export const pending = (eventId: string) => load<Pending[]>(pKey(eventId), []);
export const deviceName = () => load<string>('gate:device', '');
export const setDeviceName = (n: string) => save('gate:device', n.trim().slice(0, 60));

export async function download(eventId: string): Promise<Manifest> {
	const r = await api<{ tickets?: ManifestTicket[]; serverTime: string }>(`/api/v1/events/${encodeURIComponent(eventId)}/checkin/manifest`);
	const m = { eventId, tickets: r.tickets ?? [], offsetMs: Date.parse(r.serverTime) - Date.now(), savedAt: Date.now() };
	save(mKey(eventId), m);
	return m;
}

/**
 * The offline decision, mirroring checkin-svc as far as the manifest allows.
 * A ticket missing from it is unknown here (another event, voided, or sold
 * after the download), so it is refused rather than guessed.
 */
export async function decide(m: Manifest, queued: Pending[], payload: string, nowMs: number): Promise<ScanResponse> {
	const q = parse(payload);
	const t = q && m.tickets.find((x) => x.ticketId === q.id);
	if (!q || !t || !t.qrKey) return { result: 'SCAN_RESULT_INVALID' };
	const verdict = await check(await importKey(t.qrKey), q, nowMs + m.offsetMs);
	if (verdict === 'forged') return { result: 'SCAN_RESULT_INVALID' };
	if (verdict === 'stale') return { result: 'SCAN_RESULT_EXPIRED_QR' };
	const ticket = { ticketId: t.ticketId, holderName: t.holderName, tierName: t.tierName, code: t.code };
	const first = t.checkedInAt ?? queued.find((p) => p.ticketId === t.ticketId)?.scannedAt;
	if (first) return { result: 'SCAN_RESULT_ALREADY_USED', ticket, firstCheckedInAt: first };
	return { result: 'SCAN_RESULT_ADMITTED', ticket };
}

/** One scan: the server when reachable, the manifest when not. */
export async function scan(eventId: string, payload: string): Promise<Outcome> {
	try {
		const r = await api<ScanResponse>(`/api/v1/events/${encodeURIComponent(eventId)}/checkin/scan`, {
			method: 'POST',
			body: { payload, deviceId: deviceName() || 'Aplikasi Golan' }
		});
		if (r.result === 'SCAN_RESULT_ADMITTED' && r.ticket) mark(eventId, r.ticket.ticketId, new Date().toISOString());
		return { ...r, offline: false };
	} catch (e) {
		if (!offline(e)) throw e;
	}
	const m = manifest(eventId);
	if (!m) throw new Error('no-manifest');
	const queued = pending(eventId);
	const r = await decide(m, queued, payload, Date.now());
	if (r.result === 'SCAN_RESULT_ADMITTED' && r.ticket) {
		save(pKey(eventId), [...queued, { ticketId: r.ticket.ticketId, scannedAt: new Date(Date.now() + m.offsetMs).toISOString() }]);
	}
	return { ...r, offline: true };
}

/** Remember an online admission so a later offline scan of the same ticket is caught here too. */
function mark(eventId: string, ticketId: string, at: string) {
	const m = manifest(eventId);
	const t = m?.tickets.find((x) => x.ticketId === ticketId);
	if (m && t && !t.checkedInAt) {
		t.checkedInAt = at;
		save(mKey(eventId), m);
	}
}

export type SyncResult = { ticketId: string; result: ScanResult; firstCheckedInAt?: string };

/**
 * Uploads queued offline scans. Returns the ones another gate got to first
 * (duplicates staff should follow up). The queue is cleared only after the
 * server answered, so a failed upload loses nothing.
 */
export async function sync(eventId: string): Promise<SyncResult[]> {
	const queued = pending(eventId);
	if (!queued.length) return [];
	const { results = [] } = await api<{ results?: SyncResult[] }>(`/api/v1/events/${encodeURIComponent(eventId)}/checkin/sync`, {
		method: 'POST',
		body: { deviceId: deviceName() || 'Aplikasi Golan', scans: queued }
	});
	// Scans queued while the upload ran stay for the next sync.
	const sent = new Set(queued.map((p) => p.ticketId));
	save(pKey(eventId), pending(eventId).filter((p) => !sent.has(p.ticketId)));
	for (const r of results) if (r.firstCheckedInAt) mark(eventId, r.ticketId, r.firstCheckedInAt);
	return results.filter((r) => r.result !== 'SCAN_RESULT_ADMITTED');
}

/** Any event with scans not yet uploaded (sign-out must not lose them). */
export const anyPending = () => Object.keys(localStorage).some((k) => k.startsWith('gate:pending:') && load<Pending[]>(k, []).length > 0);

/** Drops manifests (they hold QR keys) but never unsynced scans. */
export const forget = () => clear('gate:manifest:');
