import { ApiError } from './api.ts';

/** For dashboards: a 403 means "this role may not see this part", so show it empty instead of failing the page. */
export const tolerant = <T>(p: Promise<T>, empty: T): Promise<T> =>
	p.catch((e) => (e instanceof ApiError && (e.status === 403 || e.status === 404) ? empty : Promise.reject(e)));
