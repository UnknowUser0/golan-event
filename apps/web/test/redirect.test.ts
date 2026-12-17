import { describe, expect, it } from 'vitest';
import { safeBack } from '../src/lib/redirect.ts';

describe('safeBack', () => {
	it('keeps same-site paths', () => expect(safeBack('/penyelenggara/1?a=b')).toBe('/penyelenggara/1?a=b'));
	it.each([null, '', 'https://evil.test', '//evil.test', '/\\evil.test', 'javascript:alert(1)'])(
		'drops %s',
		(v) => expect(safeBack(v)).toBe('/')
	);
});
