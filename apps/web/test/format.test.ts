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
