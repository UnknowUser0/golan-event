import { APP_ENV, DEV_MOCK, SENTRY_DSN } from '$app/env/private';
import { api } from '#lib/server/api.ts';
import type { User } from '@golan/ui/types';
import type { LayoutServerLoad } from './$types';

// A Sentry DSN is public by design (it only accepts events), so the browser
// may read it; keeping it in server env avoids a second build-time variable.
const sentry = SENTRY_DSN ? { dsn: SENTRY_DSN, environment: APP_ENV } : null;

export const load: LayoutServerLoad = async (event) => {
	if (!(await event.locals.logtoClient.isAuthenticated())) return { me: null, sentry, mock: !!DEV_MOCK };
	// GetMe also creates the profile on first sign-in and returns roles.
	try {
		const { user } = await api<{ user: User }>(event, '/api/v1/me');
		return { me: user, sentry, mock: !!DEV_MOCK };
	} catch {
		return { me: null, sentry, mock: !!DEV_MOCK };
	}
};
