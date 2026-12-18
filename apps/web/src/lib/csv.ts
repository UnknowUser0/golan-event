/** Rows to CSV (RFC 4180, BOM so Excel reads UTF-8). A leading = + - @ is prefixed with ' so a cell can't run as a formula. */
export function csv(rows: string[][]): string {
	const cell = (v: string) => {
		const s = /^[=+\-@\t\r]/.test(v) ? `'${v}` : v;
		return /[",\r\n]/.test(s) ? `"${s.replace(/"/g, '""')}"` : s;
	};
	return '\uFEFF' + rows.map((r) => r.map(cell).join(',')).join('\r\n') + '\r\n';
}
