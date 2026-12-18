import { describe, expect, it } from 'vitest';
import { BANKS, accountError, groupAccount } from '../src/lib/banks';

describe('banks', () => {
	it('has unique lowercase codes the backend accepts', () => {
		const codes = BANKS.map((b) => b.value);
		expect(new Set(codes).size).toBe(codes.length);
		expect(codes.every((c) => /^[a-z0-9_]{2,30}$/.test(c))).toBe(true);
		expect(codes).toContain('bca');
	});
	it('groups digits by four', () => {
		expect(groupAccount('1234567890')).toBe('1234 5678 90');
		expect(groupAccount('1234')).toBe('1234');
	});
	it('checks length per bank', () => {
		expect(accountError('bca', '1234567890')).toBe('');
		expect(accountError('bca', '12345')).toMatch(/10 digit/);
		expect(accountError('', '1234567890')).toMatch(/bank/);
		expect(accountError('aceh', '12345')).toBe('');
		expect(accountError('aceh', '1234')).toMatch(/minimal/);
	});
});
