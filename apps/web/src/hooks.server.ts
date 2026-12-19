import * as Sentry from '@sentry/node';
import { handleLogto, UserScope } from '@logto/sveltekit';
import { redirect } from '@sveltejs/kit';
import type { Handle, HandleServerError } from '@sveltejs/kit/hooks';
import {
	APP_ENV,
	DEV_MOCK,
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
const real = handleLogto(
	{
		endpoint: LOGTO_ENDPOINT,
		appId: LOGTO_APP_ID,
		appSecret: LOGTO_APP_SECRET,
		resources: [LOGTO_API_RESOURCE],
		scopes: [UserScope.Email, UserScope.Profile]
	},
	{ encryptionKey: LOGTO_COOKIE_ENCRYPTION_KEY }
);

// Dev mock: a stand-in for the Logto client. The role comes from a cookie that
// the /dev page sets, so no sign-in service is needed.
const mockHandle: Handle = ({ event, resolve }) => {
	const signedIn = event.cookies.get('golan-dev') !== 'tamu';
	const go = (to: string, role: string) => {
		event.cookies.set('golan-dev', role, { path: '/', httpOnly: true, sameSite: 'lax', secure: false });
		redirect(303, to);
	};
	event.locals.logtoClient = {
		isAuthenticated: async () => signedIn,
		getAccessToken: async () => 'mock',
		signIn: async (o: { postRedirectUri?: string }) => go(o.postRedirectUri ?? '/', 'pengguna'),
		signOut: async () => go('/', 'tamu')
	} as unknown as App.Locals['logtoClient'];
	return resolve(event);
};
// Node serves HTML uncompressed; gzip it here so the page does not depend on the proxy doing it.
const gzipHtml: Handle = async ({ event, resolve }) => {
	const res = await (DEV_MOCK ? mockHandle : real)({ event, resolve });
	if (!res.body || res.headers.get('content-encoding') || !res.headers.get('content-type')?.startsWith('text/html')) return res;
	if (!/\bgzip\b/.test(event.request.headers.get('accept-encoding') ?? '')) return res;
	const headers = new Headers(res.headers);
	headers.set('content-encoding', 'gzip');
	headers.append('vary', 'accept-encoding');
	headers.delete('content-length');
	return new Response(res.body.pipeThrough(new CompressionStream('gzip')), { status: res.status, statusText: res.statusText, headers });
};
export const handle: Handle = gzipHtml;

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
	console.error('unhandled', caught.event.route.id, caught.error);
	// The route id, not the URL: URLs can carry ticket or order ids.
	if (SENTRY_DSN) Sentry.captureException(caught.error, { tags: { route: caught.event.route.id ?? 'unknown' } });
	return { message: 'Terjadi kesalahan. Silakan coba lagi.' };
};
