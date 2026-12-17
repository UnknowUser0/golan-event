import { api } from '#lib/server/api.ts';
import type { User } from '@golan/ui/types';
import type { LayoutServerLoad } from './$types';

export const load: LayoutServerLoad = async (event) => {
	if (!(await event.locals.logtoClient.isAuthenticated())) return { me: null };
	// GetMe also creates the profile on first sign-in and returns roles.
	try {
		const { user } = await api<{ user: User }>(event, '/api/v1/me');
		return { me: user };
	} catch {
		return { me: null };
	}
};
