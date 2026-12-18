import { expect, test } from 'vitest';
import { csv } from '../src/lib/csv.ts';

test('quotes cells and defuses formulas', () => {
	expect(csv([['a,b', 'say "hi"', '=SUM(A1)', 'ok']])).toBe('\uFEFF"a,b","say ""hi""",\'=SUM(A1),ok\r\n');
});
