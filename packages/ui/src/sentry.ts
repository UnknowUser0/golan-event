// Browser error reporting for the web and mobile apps. The SDK is loaded only
// when a DSN is configured, so a deployment without Sentry ships none of it.
type SentryModule = typeof import('@sentry/browser');

let sdk: SentryModule | undefined;

export async function startSentry(cfg: { dsn: string; environment: string } | null) {
	if (!cfg || sdk) return;
	const mod = await import('@sentry/browser');
	// Errors only (no replay or tracing), and none of the visitor's data: query
	// strings and headers can carry order ids.
	mod.init({
		dsn: cfg.dsn,
		environment: cfg.environment,
		dataCollection: {
			userInfo: false,
			cookies: false,
			httpHeaders: false,
			httpBodies: [],
			urlQueryParams: false,
			stackFrameVariables: false
		}
	});
	sdk = mod;
}

export function report(error: unknown) {
	sdk?.captureException(error);
}
