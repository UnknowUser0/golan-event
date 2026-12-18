import { api } from '#lib/server/api.ts';
import type { User } from '@golan/ui/types';
import type { PageServerLoad } from './$types';

const SIZE = 20;

export const load: PageServerLoad = async (event) => {
	const p = event.url.searchParams;
	const q = (p.get('q') ?? '').trim().slice(0, 100);
	const page = p.get('page') ?? '';
	const args = new URLSearchParams({ query: q, pageSize: String(SIZE) });
	if (page) args.set('pageToken', page);
	const r = await api<{ users?: User[]; nextPageToken?: string }>(event, `/api/v1/admin/users?${args}`);
	return { users: r.users ?? [], next: r.nextPageToken ?? '', q, page, size: SIZE };
};
