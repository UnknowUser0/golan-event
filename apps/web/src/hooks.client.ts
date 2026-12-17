import type { HandleClientError } from '@sveltejs/kit/hooks';
import { report } from '@golan/ui/sentry';

// Bugs thrown while loading or rendering on the client. report() is a no-op
// until the layout has started Sentry, so nothing is sent without a DSN.
export const handleError: HandleClientError = (caught) => {
	if (caught.kind !== 'unknown') return;
	report(caught.error);
	return { message: 'Terjadi kesalahan. Silakan coba lagi.' };
};
