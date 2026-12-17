/**
 * Rotating ticket QR, the browser half of pkg/ticketqr (Go). The server
 * hands the holder a per-ticket key; the page signs "<UUID>:<step>" every
 * 30 s so a screenshot or forwarded image stops working within a minute.
 * apps/web/test/ticketqr.test.ts pins the same vector as the Go test.
 * The mobile scanner uses check() to admit tickets from its offline manifest.
 */
export const STEP_MS = 30_000;

export const stepOf = (ms: number) => Math.floor(ms / STEP_MS);

/** qrKey arrives as base64 (proto bytes in JSON). */
export function importKey(b64: string): Promise<CryptoKey> {
	const raw = Uint8Array.from(atob(b64), (c) => c.charCodeAt(0));
	return crypto.subtle.importKey('raw', raw, { name: 'HMAC', hash: 'SHA-256' }, false, ['sign']);
}

/** The text the QR carries at time ms (server clock). */
export async function payload(key: CryptoKey, ticketId: string, ms: number): Promise<string> {
	const id = ticketId.toUpperCase();
	const step = stepOf(ms);
	return `GLN1:${id}:${step}:${await mac(key, id, step)}`;
}

async function mac(key: CryptoKey, id: string, step: number): Promise<string> {
	const sig = new Uint8Array(await crypto.subtle.sign('HMAC', key, new TextEncoder().encode(`${id}:${step}`)));
	return Array.from(sig.subarray(0, 8), (b) => b.toString(16).padStart(2, '0')).join('').toUpperCase();
}

const UUID = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i;

/** Splits a scanned QR like pkg/ticketqr.Parse; null if it isn't one of ours. */
export function parse(p: string): { id: string; step: number; sig: string } | null {
	const parts = p.trim().split(':');
	if (parts.length !== 4 || parts[0] !== 'GLN1' || !UUID.test(parts[1]) || !/^\d+$/.test(parts[2]) || !/^[0-9a-f]{16}$/i.test(parts[3])) {
		return null;
	}
	return { id: parts[1].toLowerCase(), step: Number(parts[2]), sig: parts[3].toUpperCase() };
}

/**
 * Same rule as pkg/ticketqr.Check: the MAC first (so a forger learns
 * nothing from timing), then the step within one either side of now.
 * ponytail: plain string compare, not constant time; it runs on a gate's
 * own phone, where an attacker can't time it.
 */
export async function check(key: CryptoKey, q: { id: string; step: number; sig: string }, nowMs: number): Promise<'ok' | 'forged' | 'stale'> {
	if ((await mac(key, q.id.toUpperCase(), q.step)) !== q.sig) return 'forged';
	return Math.abs(stepOf(nowMs) - q.step) > 1 ? 'stale' : 'ok';
}
