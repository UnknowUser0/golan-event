const ymd = (iso: string, tz: string) => new Intl.DateTimeFormat('en-CA', { timeZone: tz }).format(new Date(iso));

/** Calendar days an event spans in its own zone; mirrors checkin-svc, so an overnight show counts 2. */
export function eventDays(startsAt?: string, endsAt?: string, tz = 'Asia/Jakarta'): number {
	if (!startsAt || !endsAt) return 1;
	const a = Date.parse(ymd(startsAt, tz));
	const b = Date.parse(ymd(new Date(Date.parse(endsAt) - 1000).toISOString(), tz));
	return Math.max(1, Math.round((b - a) / 86_400_000) + 1);
}
