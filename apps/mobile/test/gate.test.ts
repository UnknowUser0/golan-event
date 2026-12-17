import { describe, expect, it } from 'vitest';
import { importKey, payload } from '@golan/ui/ticketqr';
import { decide, type Manifest } from '#lib/gate.ts';
import { fireAt, idFor, LEAD_MS } from '#lib/reminder.ts';

// The pkg/ticketqr test vector key.
const keyHex = 'fb5561edcdb9b4365ead69a76f8d60e168573dfa85e577df387e1a6df070c383';
const qrKey = btoa(String.fromCharCode(...keyHex.match(/../g)!.map((h) => parseInt(h, 16))));
const id = '3f2b8c1e-9d4a-4b7e-8f00-1a2b3c4d5e6f';
const now = 1_800_000_000_000;
const ticket = { ticketId: id, qrKey, holderName: 'Ana', tierName: 'Reguler', code: 'C1' };
const m = (over: Partial<Manifest> = {}): Manifest => ({ eventId: 'e1', tickets: [ticket], offsetMs: 0, savedAt: now, ...over });
const qr = async (ms = now) => payload(await importKey(qrKey), id, ms);

describe('offline gate', () => {
	it('admits a fresh QR from the manifest', async () => {
		const r = await decide(m(), [], await qr(), now);
		expect(r.result).toBe('SCAN_RESULT_ADMITTED');
		expect(r.ticket?.holderName).toBe('Ana');
	});
	it('refuses a second entry, from the manifest or this phone’s queue', async () => {
		const used = m({ tickets: [{ ...ticket, checkedInAt: '2026-12-20T10:00:00Z' }] });
		expect((await decide(used, [], await qr(), now)).result).toBe('SCAN_RESULT_ALREADY_USED');
		const queued = [{ ticketId: id, scannedAt: '2026-12-20T10:05:00Z' }];
		const r = await decide(m(), queued, await qr(), now);
		expect(r.result).toBe('SCAN_RESULT_ALREADY_USED');
		expect(r.firstCheckedInAt).toBe('2026-12-20T10:05:00Z');
	});
	it('refuses screenshots, forgeries and strangers', async () => {
		expect((await decide(m(), [], await qr(now - 90_000), now)).result).toBe('SCAN_RESULT_EXPIRED_QR');
		const forged = (await qr()).slice(0, -1) + 'B';
		expect((await decide(m(), [], forged, now)).result).toBe('SCAN_RESULT_INVALID');
		expect((await decide(m({ tickets: [] }), [], await qr(), now)).result).toBe('SCAN_RESULT_INVALID');
		expect((await decide(m(), [], 'https://example.com', now)).result).toBe('SCAN_RESULT_INVALID');
	});
	it('judges time on the server clock, not the phone’s', async () => {
		// The phone runs 5 minutes slow; the manifest's offset corrects it.
		const slow = now - 5 * 60_000;
		expect((await decide(m(), [], await qr(), slow)).result).toBe('SCAN_RESULT_EXPIRED_QR');
		expect((await decide(m({ offsetMs: 5 * 60_000 }), [], await qr(), slow)).result).toBe('SCAN_RESULT_ADMITTED');
	});
});

describe('war reminder', () => {
	it('rings ten minutes early on the phone clock', () => {
		const opens = '2026-12-20T03:00:00Z';
		expect(fireAt(opens, 0).getTime()).toBe(Date.parse(opens) - LEAD_MS);
		// Phone 1 minute fast (server − phone = −60 s): ring 1 minute later by its clock.
		expect(fireAt(opens, -60_000).getTime()).toBe(Date.parse(opens) - LEAD_MS + 60_000);
	});
	it('gives each event a stable 32-bit id', () => {
		expect(idFor('e1')).toBe(idFor('e1'));
		expect(idFor('e1')).not.toBe(idFor('e2'));
		expect(Number.isInteger(idFor(id)) && Math.abs(idFor(id)) < 2 ** 31).toBe(true);
	});
});
