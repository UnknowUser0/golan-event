import { handleLogto, UserScope } from '@logto/sveltekit';
import {
	APP_ENV,
	LOGTO_API_RESOURCE,
	LOGTO_APP_ID,
	LOGTO_APP_SECRET,
	LOGTO_COOKIE_ENCRYPTION_KEY,
	LOGTO_ENDPOINT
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
