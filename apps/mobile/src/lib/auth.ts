import { BaseClient, generateCodeChallenge, generateCodeVerifier, generateState } from '@logto/browser';
import { getCurrent, onOpenUrl } from '@tauri-apps/plugin-deep-link';
import { openUrl } from '@tauri-apps/plugin-opener';
import { LOGTO_API_RESOURCE, LOGTO_APP_ID, LOGTO_ENDPOINT, REDIRECT_URI } from './config.ts';

/**
 * Logto in a native app: sign-in runs in the system browser (Google refuses
 * embedded webviews) and comes back through the id.golan.app:// deep link.
 * Tokens live in localStorage, which is private to the app.
 * ponytail: refresh token in plain app storage, readable on a rooted phone —
 * move it to the OS keychain (tauri-plugin-stronghold or a keyring plugin)
 * if that risk matters more than the dependency.
 */
const prefix = `logto:${LOGTO_APP_ID}:`;
export const logto = new BaseClient(
	{ endpoint: LOGTO_ENDPOINT, appId: LOGTO_APP_ID, resources: [LOGTO_API_RESOURCE], scopes: ['email', 'profile'] },
	{
		// localStorage, not the browser SDK's sessionStorage: the phone may
		// kill the app while the user is in the browser, and the sign-in
		// must survive that.
		storage: {
			getItem: async (k) => localStorage.getItem(prefix + k),
			setItem: async (k, v) => localStorage.setItem(prefix + k, v),
			removeItem: async (k) => localStorage.removeItem(prefix + k)
		},
		navigate: async (url, p) => {
			if (p.for !== 'post-sign-in') await openUrl(url);
		},
		generateState,
		generateCodeVerifier,
		generateCodeChallenge
	}
);

export const signIn = () => logto.signIn(REDIRECT_URI);

/** Clears the tokens here, then ends the Logto session in the browser so the next sign-in can pick another Google account. */
export const signOut = () => logto.signOut(REDIRECT_URI);

/**
 * Finishes a sign-in when the browser hands the callback back, at start or
 * while running. Calls done() after tokens are stored. A sign-out callback
 * (no code) is ignored.
 */
export async function listen(done: () => void) {
	const handle = async (urls: string[] | null) => {
		const url = urls?.find((u) => u.startsWith(REDIRECT_URI) && new URL(u).searchParams.has('code'));
		if (!url) return;
		try {
			await logto.handleSignInCallback(url);
			done();
		} catch (e) {
			// A stale or replayed callback: the user simply signs in again.
			console.warn('sign-in callback failed', e);
		}
	};
	await handle(await getCurrent());
	await onOpenUrl(handle);
}
