import { api } from '#lib/server/api.ts';
import type { AuditEntry } from '@golan/ui/types';
import type { PageServerLoad } from './$types';

const services = ['organizer-svc', 'user-svc', 'event-svc', 'order-svc', 'payout-svc'];

export const load: PageServerLoad = async (event) => {
	await event.parent();
	const p = event.url.searchParams;
	const service = services.includes(p.get('service') ?? '') ? p.get('service')! : '';
	const target = (p.get('target') ?? '').trim();
	const q = new URLSearchParams({ pageSize: '25' });
	if (service) q.set('service', service);
	if (target) q.set('targetId', target);
	if (p.get('page')) q.set('pageToken', p.get('page')!);
	const r = await api<{ entries?: AuditEntry[]; nextPageToken?: string }>(event, `/api/v1/admin/audit-log?${q}`);
	return { entries: r.entries ?? [], next: r.nextPageToken ?? '', page: p.get('page') ?? '', service, target, services };
};
