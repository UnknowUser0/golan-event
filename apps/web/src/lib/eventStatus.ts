// The one status label a card shows, most urgent first. Pure, so it is tested.
export type EventStatus = { label: 'Sold out' | 'Hampir habis' | 'Ruang tunggu aktif' | 'Segera'; tone: 'urgent' | 'warn' | 'info' | 'good' };

type Input = { startsAt: string; waitingRoom: boolean; tiers: { id: string; quota: number }[] };

const SOON_MS = 7 * 86_400_000;

/** `left` is seats remaining per tier id; a tier missing from it is treated as unknown (not sold out). */
export function eventStatus(e: Input, left: Record<string, number>, now: number): EventStatus | null {
	const known = e.tiers.filter((t) => t.id in left);
	if (known.length && known.length === e.tiers.length && known.every((t) => left[t.id] <= 0)) return { label: 'Sold out', tone: 'urgent' };
	const quota = known.reduce((n, t) => n + t.quota, 0);
	const remaining = known.reduce((n, t) => n + Math.max(0, left[t.id]), 0);
	if (quota > 0 && remaining / quota <= 0.2) return { label: 'Hampir habis', tone: 'warn' };
	if (e.waitingRoom) return { label: 'Ruang tunggu aktif', tone: 'info' };
	const until = Date.parse(e.startsAt) - now;
	if (until > 0 && until <= SOON_MS) return { label: 'Segera', tone: 'good' };
	return null;
}
