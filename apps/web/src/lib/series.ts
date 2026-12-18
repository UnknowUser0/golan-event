// Buckets dated values for the dashboard charts. Every bucket exists, even with 0.
type Item = { at?: string; v: number };
const sum = (items: Item[], from: number, to: number) => items.reduce((n, i) => { const t = Date.parse(i.at ?? ''); return t >= from && t < to ? n + i.v : n; }, 0);

/** The last `days` days, oldest first, labelled "12/12". */
export function lastDays(items: Item[], days = 14, now = Date.now()) {
	const start = new Date(now); start.setHours(0, 0, 0, 0);
	return Array.from({ length: days }, (_, k) => {
		const d = new Date(start); d.setDate(d.getDate() - (days - 1 - k));
		const e = new Date(d); e.setDate(e.getDate() + 1);
		return { label: `${d.getDate()}/${d.getMonth() + 1}`, value: sum(items, +d, +e), hint: d.toLocaleDateString('id-ID', { weekday: 'long', day: 'numeric', month: 'long' }) };
	});
}

/** The last `n` calendar months, oldest first, labelled "Des". */
export function lastMonths(items: Item[], n = 6, now = Date.now()) {
	const cur = new Date(now);
	return Array.from({ length: n }, (_, k) => {
		const d = new Date(cur.getFullYear(), cur.getMonth() - (n - 1 - k), 1);
		const e = new Date(d.getFullYear(), d.getMonth() + 1, 1);
		return { label: d.toLocaleDateString('id-ID', { month: 'short' }), value: sum(items, +d, +e), hint: d.toLocaleDateString('id-ID', { month: 'long', year: 'numeric' }) };
	});
}
