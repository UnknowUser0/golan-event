import type { User } from '@golan/ui/types';
import { api } from '#lib/api.ts';
import { logto } from '#lib/auth.ts';

// A universal load, so the sign-in callback's goto(invalidateAll) reruns it.
export async function load() {
	if (!(await logto.isAuthenticated())) return { me: null as User | null, error: '' };
	try {
		return { me: (await api<{ user: User }>('/api/v1/me')).user, error: '' };
	} catch {
		// Offline or expired: the page still offers sign-out.
		return { me: null as User | null, error: 'Profil tidak bisa dimuat sekarang.' };
	}
}
