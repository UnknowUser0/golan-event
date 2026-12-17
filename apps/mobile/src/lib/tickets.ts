import type { Ticket } from '@golan/ui/types';
import { api } from './api.ts';
import { clear, load, save } from './store.ts';

/**
 * The holder's tickets, kept on the phone so the rotating QR still draws
 * with no signal at the venue (spec §11). Each entry carries the ticket's
 * QR key; the clock offset makes the phone draw on server time.
 */
export type Held = { ticket: Ticket; qrKey: string };
type Cache = { tickets: Held[]; offsetMs: number; savedAt: number };

const KEY = 'tickets:v1';

export const cached = (): Cache => load<Cache>(KEY, { tickets: [], offsetMs: 0, savedAt: 0 });

/**
 * Fetches the list, then each drawable ticket's key.
 * ponytail: one GetTicket per valid ticket — add qr keys to ListMyTickets
 * if people start holding dozens.
 */
export async function refresh(): Promise<Cache> {
	const { tickets = [] } = await api<{ tickets?: Ticket[] }>('/api/v1/me/tickets');
	let offsetMs = 0;
	const held = await Promise.all(
		tickets.map(async (t): Promise<Held> => {
			if (t.status !== 'TICKET_STATUS_VALID') return { ticket: t, qrKey: '' };
			const r = await api<{ ticket: Ticket; qrKey?: string; serverTime: string }>(`/api/v1/tickets/${encodeURIComponent(t.id)}`);
			offsetMs = Date.parse(r.serverTime) - Date.now();
			return { ticket: r.ticket, qrKey: r.qrKey ?? '' };
		})
	);
	const c = { tickets: held, offsetMs, savedAt: Date.now() };
	save(KEY, c);
	return c;
}

export const forget = () => clear('tickets:');
