import { defineEnvVars } from '@sveltejs/kit/env';

// Every value is required: the server refuses to start with a missing one
// instead of falling back to a silent default (spec §8).
// DEV_MOCK=1 (npm run dev:mock) runs the app on fixtures with no backend, so
// the required values fall back to placeholders. It can never run in production.
const mock = process.env.DEV_MOCK === '1';
if (mock && process.env.APP_ENV === 'production') throw new Error('DEV_MOCK must not be set when APP_ENV=production');
const required = (name: string) => (v: string | undefined) => {
	if (!v && mock) return 'mock';
	if (!v) throw new Error(`${name} is required (see .env.example)`);
	return v;
};

// The dev-only value check needs APP_ENV too, so it lives in hooks.server.ts.
const cookieKey = (v: string | undefined) => {
	const key = mock && !v ? 'mock-only-key-not-used-0123456789abcdef' : required('LOGTO_COOKIE_ENCRYPTION_KEY')(v);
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
	DEV_MOCK: { schema: (v) => (v === '1' ? '1' : ''), description: '1 = fixtures instead of the backend (development only)' },
	// Shown on the organizer block of the home page; leave blank to hide the numbers.
	FEE_BPS: { schema: (v) => v || (mock ? '500' : ''), description: 'Platform fee, basis points (500 = 5%)' },
	FEE_FLAT_IDR: { schema: (v) => v || (mock ? '2500' : ''), description: 'Flat fee per ticket, rupiah' },
	PAYOUT_DAY: { schema: (v) => v || (mock ? '25' : ''), description: 'Day of month payouts are sent' },
	PAYOUT_HOLD_DAYS: { schema: (v) => v || (mock ? '3' : ''), description: 'Days after the event before funds can be withdrawn' },
	SENTRY_DSN: { schema: (v) => v ?? '' }
});
