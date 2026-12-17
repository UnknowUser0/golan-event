import { describe, expect, it } from 'vitest';
import { bpsToPercent, eventRef, feeFor, percentToBps, rupiahInput } from '../src/lib/admin';

describe('admin helpers', () => {
	it('parses a fee percent into basis points', () => {
		expect(percentToBps('5')).toBe(500);
		expect(percentToBps('2,5')).toBe(250);
		expect(percentToBps('0.75')).toBe(75);
		expect(percentToBps('100')).toBe(10_000);
		expect(percentToBps('100,01')).toBeNull();
		expect(percentToBps('-1')).toBeNull();
		expect(percentToBps('abc')).toBeNull();
		expect(bpsToPercent(250)).toBe('2,5');
	});
	it('previews the fee like order-svc (capped, free is free)', () => {
		expect(feeFor(100_000, 1, 500, 0)).toBe(5_000);
		expect(feeFor(100_000, 2, 500, 2_000)).toBe(9_000);
		expect(feeFor(1_000, 1, 500, 5_000)).toBe(1_000);
		expect(feeFor(0, 3, 500, 5_000)).toBe(0);
	});
	it('takes an event link, slug or id', () => {
		expect(eventRef('https://golan.id/acara/konser-jazz/')).toBe('konser-jazz');
		expect(eventRef('/acara/konser-jazz')).toBe('konser-jazz');
		expect(eventRef(' 0193-abc ')).toBe('0193-abc');
	});
	it('reads rupiah amounts', () => {
		expect(rupiahInput('1.500.000')).toBe(1_500_000);
		expect(rupiahInput('Rp50000')).toBe(50_000);
		expect(rupiahInput('12,5')).toBeNull();
		expect(rupiahInput('')).toBeNull();
	});
});
