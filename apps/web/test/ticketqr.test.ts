import { describe, expect, it } from 'vitest';
import { importKey, payload, stepOf } from '../src/lib/ticketqr.ts';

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
});
