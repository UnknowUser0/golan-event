import { defineEnvVars } from '@sveltejs/kit/env';

// Every value is required: the server refuses to start with a missing one
// instead of falling back to a silent default (spec §8).
const required = (name: string) => (v: string | undefined) => {
	if (!v) throw new Error(`${name} is required (see .env.example)`);
	return v;
};

// The dev-only value check needs APP_ENV too, so it lives in hooks.server.ts.
const cookieKey = (v: string | undefined) => {
	const key = required('LOGTO_COOKIE_ENCRYPTION_KEY')(v);
	if (key.length < 32) throw new Error('LOGTO_COOKIE_ENCRYPTION_KEY must be at least 32 characters');
	return key;
};

export const variables = defineEnvVars({
	WEB_ORIGIN: { schema: required('WEB_ORIGIN'), description: 'Public URL of this app (OAuth redirects)' },
	API_URL: { schema: required('API_URL'), description: 'Envoy gateway base URL, server-side only' },
	LOGTO_ENDPOINT: { schema: required('LOGTO_ENDPOINT') },
	LOGTO_APP_ID: { schema: required('LOGTO_APP_ID') },
	LOGTO_APP_SECRET: { schema: required('LOGTO_APP_SECRET') },
	LOGTO_API_RESOURCE: { schema: required('LOGTO_API_RESOURCE') },
	LOGTO_COOKIE_ENCRYPTION_KEY: { schema: cookieKey, description: '>=32 chars; encrypts the session cookie' },
	TURNSTILE_SITE_KEY: { schema: required('TURNSTILE_SITE_KEY'), description: 'Cloudflare Turnstile widget key (waiting room)' },
	CENTRIFUGO_PUBLIC_URL: { schema: required('CENTRIFUGO_PUBLIC_URL'), description: 'WebSocket URL browsers use for live queue progress' },
	APP_ENV: { schema: (v) => v || 'development', description: 'development | production' },
	SENTRY_DSN: { schema: (v) => v ?? '' }
});
