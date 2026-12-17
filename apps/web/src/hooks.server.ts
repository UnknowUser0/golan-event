import * as Sentry from '@sentry/node';
import { handleLogto, UserScope } from '@logto/sveltekit';
import type { HandleServerError } from '@sveltejs/kit/hooks';
import {
	APP_ENV,
	LOGTO_API_RESOURCE,
	LOGTO_APP_ID,
	LOGTO_APP_SECRET,
	LOGTO_COOKIE_ENCRYPTION_KEY,
	LOGTO_ENDPOINT,
	SENTRY_DSN
} from '$app/env/private';

// Mirrors pkg/config.Secret: the dev-only key from .env.example must never
// protect real sessions. Throwing here stops the server before it listens.
if (APP_ENV === 'production' && LOGTO_COOKIE_ENCRYPTION_KEY.startsWith('dev-only')) {
	throw new Error('LOGTO_COOKIE_ENCRYPTION_KEY still has the dev-only value from .env.example');
}

// The web server is the BFF: Logto tokens live in an encrypted, httpOnly
// session cookie and never reach browser JavaScript.
export const handle = handleLogto(
	{
		endpoint: LOGTO_ENDPOINT,
		appId: LOGTO_APP_ID,
		appSecret: LOGTO_APP_SECRET,
		resources: [LOGTO_API_RESOURCE],
		scopes: [UserScope.Email, UserScope.Profile]
	},
	{ encryptionKey: LOGTO_COOKIE_ENCRYPTION_KEY }
);

// Sentry stays off until SENTRY_DSN is set (spec §3). Collection is cut to the
// error itself: the session cookie, headers, bodies and query strings can carry
// tokens or order ids, and the user's identity is not needed to fix a crash.
if (SENTRY_DSN) {
	Sentry.init({
		dsn: SENTRY_DSN,
		environment: APP_ENV,
		dataCollection: {
			userInfo: false,
			cookies: false,
			httpHeaders: false,
			httpBodies: [],
			urlQueryParams: false,
			stackFrameVariables: false
		}
	});
}

// Only unknown errors (bugs) are reported: app errors such as a 404 or a sold
// out tier, and framework errors, are expected outcomes.
export const handleError: HandleServerError = (caught) => {
	if (caught.kind !== 'unknown') return;
	// The route id, not the URL: URLs can carry ticket or order ids.
	if (SENTRY_DSN) Sentry.captureException(caught.error, { tags: { route: caught.event.route.id ?? 'unknown' } });
	return { message: 'Terjadi kesalahan. Silakan coba lagi.' };
};
