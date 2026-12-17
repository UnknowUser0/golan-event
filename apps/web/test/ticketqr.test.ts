import { describe, expect, it } from 'vitest';
import { check, importKey, parse, payload, stepOf } from '@golan/ui/ticketqr';

// Same vector as pkg/ticketqr/ticketqr_test.go.
const keyHex = 'fb5561edcdb9b4365ead69a76f8d60e168573dfa85e577df387e1a6df070c383';
const b64 = btoa(String.fromCharCode(...keyHex.match(/../g)!.map((h) => parseInt(h, 16))));

describe('ticket QR', () => {
	it('matches the Go implementation', async () => {
		const key = await importKey(b64);
		expect(await payload(key, '3f2b8c1e-9d4a-4b7e-8f00-1a2b3c4d5e6f', 1_800_000_000_000)).toBe(
			'GLN1:3F2B8C1E-9D4A-4B7E-8F00-1A2B3C4D5E6F:60000000:EE16B35F73072E8A'
		);
	});
	it('changes every 30 seconds', () => {
		expect(stepOf(1_800_000_029_999)).toBe(60_000_000);
		expect(stepOf(1_800_000_030_000)).toBe(60_000_001);
	});
	it('checks a scanned code like the gate does', async () => {
		const key = await importKey(b64);
		const now = 1_800_000_000_000;
		const q = parse(await payload(key, '3f2b8c1e-9d4a-4b7e-8f00-1a2b3c4d5e6f', now))!;
		expect(q.id).toBe('3f2b8c1e-9d4a-4b7e-8f00-1a2b3c4d5e6f');
		expect(await check(key, q, now)).toBe('ok');
		expect(await check(key, q, now + 59_999)).toBe('ok'); // one step late
		expect(await check(key, q, now + 60_000)).toBe('stale');
		expect(await check(key, { ...q, sig: 'EE16B35F73072E8B' }, now)).toBe('forged');
		expect(await check(key, { ...q, id: '3f2b8c1e-9d4a-4b7e-8f00-1a2b3c4d5e60' }, now)).toBe('forged');
		for (const bad of ['', 'GLN1:x:1:EE16B35F73072E8A', 'GLN2:3F2B8C1E-9D4A-4B7E-8F00-1A2B3C4D5E6F:1:EE16B35F73072E8A', 'GLN1:3F2B8C1E-9D4A-4B7E-8F00-1A2B3C4D5E6F:1:EE16']) {
			expect(parse(bad)).toBeNull();
		}
	});
});
