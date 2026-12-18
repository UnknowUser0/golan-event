import { describe, expect, it } from 'vitest';
import { eventStatus } from '../src/lib/eventStatus.ts';

const now = Date.parse('2026-12-01T00:00:00Z');
const day = 86_400_000;
const ev = (over = {}) => ({ startsAt: new Date(now + 30 * day).toISOString(), waitingRoom: false, tiers: [{ id: 'a', quota: 100 }, { id: 'b', quota: 100 }], ...over });

describe('eventStatus', () => {
	it('is sold out only when every tier is known and empty', () => {
		expect(eventStatus(ev(), { a: 0, b: 0 }, now)?.label).toBe('Sold out');
		expect(eventStatus(ev(), { a: 0 }, now)?.label).not.toBe('Sold out');
	});
	it('is almost gone at 20% or less of the total quota', () => {
		expect(eventStatus(ev(), { a: 20, b: 20 }, now)?.label).toBe('Hampir habis');
		expect(eventStatus(ev(), { a: 100, b: 60 }, now)).toBeNull();
	});
	it('shows the waiting room, then soon, otherwise nothing', () => {
		expect(eventStatus(ev({ waitingRoom: true }), { a: 90, b: 90 }, now)?.label).toBe('Ruang tunggu aktif');
		expect(eventStatus(ev({ startsAt: new Date(now + 3 * day).toISOString() }), { a: 90, b: 90 }, now)?.label).toBe('Segera');
		expect(eventStatus(ev({ startsAt: new Date(now - day).toISOString() }), { a: 90, b: 90 }, now)).toBeNull();
	});
	it('prefers the more urgent label', () => {
		expect(eventStatus(ev({ waitingRoom: true }), { a: 5, b: 5 }, now)?.label).toBe('Hampir habis');
	});
	it('has no label for an event without tiers', () => {
		expect(eventStatus(ev({ tiers: [] }), {}, now)).toBeNull();
	});
});
