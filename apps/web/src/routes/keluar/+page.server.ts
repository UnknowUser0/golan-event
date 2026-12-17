import { WEB_ORIGIN } from '$app/env/private';
import type { Actions } from './$types';

export const actions: Actions = {
	default: async ({ locals }) => {
		await locals.logtoClient.signOut(WEB_ORIGIN);
	}
};
