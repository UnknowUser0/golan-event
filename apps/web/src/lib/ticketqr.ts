/**
 * Rotating ticket QR, the browser half of pkg/ticketqr (Go). The server
 * hands the holder a per-ticket key; the page signs "<UUID>:<step>" every
 * 30 s so a screenshot or forwarded image stops working within a minute.
 * test/ticketqr.test.ts pins the same vector as the Go test.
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
	const sig = new Uint8Array(await crypto.subtle.sign('HMAC', key, new TextEncoder().encode(`${id}:${step}`)));
	const hex = Array.from(sig.subarray(0, 8), (b) => b.toString(16).padStart(2, '0')).join('').toUpperCase();
	return `GLN1:${id}:${step}:${hex}`;
}
