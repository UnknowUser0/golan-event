import { WEB_ORIGIN } from '$app/env/private';
import { safeBack } from '#lib/redirect.ts';
import type { Actions } from './$types';

export const actions: Actions = {
	// Google is the only sign-in method, so skip Logto's own page.
	default: async ({ locals, url }) => {
		const back = url.searchParams.get('kembali');
		await locals.logtoClient.signIn({
			redirectUri: `${WEB_ORIGIN}/callback`,
			postRedirectUri: WEB_ORIGIN + safeBack(back),
			directSignIn: { method: 'social', target: 'google' }
		});
	}
};
