import { describe, expect, it } from 'vitest';
import { formatPrice, isoToLocal, localToISO, lowestPrice } from '../src/lib/format';

describe('format', () => {
	it('shows free tickets as Gratis', () => {
		expect(formatPrice('0')).toBe('Gratis');
		expect(formatPrice('150000').replace(/\s/g, ' ')).toBe('Rp 150.000');
	});
	it('picks the lowest tier price', () => {
		expect(lowestPrice([{ price: { idr: '50000' } }, { price: { idr: '0' } }])).toBe('Gratis');
		expect(lowestPrice([])).toBe('');
	});
	it('round-trips wall time in the event time zone', () => {
		expect(localToISO('2027-01-10T19:00', 'Asia/Jakarta')).toBe('2027-01-10T12:00:00.000Z');
		expect(localToISO('2027-01-10T19:00', 'Asia/Jayapura')).toBe('2027-01-10T10:00:00.000Z');
		expect(isoToLocal('2027-01-10T12:00:00Z', 'Asia/Jakarta')).toBe('2027-01-10T19:00');
	});
});

describe('countdown', () => {
	it('shows mm:ss and never goes negative', async () => {
		const { countdown } = await import('../src/lib/format.ts');
		expect(countdown(600_000)).toBe('10:00');
		expect(countdown(61_500)).toBe('01:01');
		expect(countdown(-5)).toBe('00:00');
	});
});

describe('formatRupiah', () => {
	it('prints zero as an amount, not as free', async () => {
		const { formatRupiah } = await import('../src/lib/format.ts');
		expect(formatRupiah(0)).toMatch(/Rp\s?0/);
		expect(formatRupiah('47500')).toMatch(/Rp\s?47\.500/);
	});
});

describe('formatTime', () => {
	it('shows wall time with the zone name', async () => {
		const { formatTime } = await import('../src/lib/format.ts');
		expect(formatTime('2026-12-31T12:00:00Z')).toBe('19.00 WIB');
		expect(formatTime('2026-12-31T12:00:00Z', 'Asia/Jayapura')).toBe('21.00 WIT');
	});
});
