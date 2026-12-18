import { API_URL, DEV_MOCK, LOGTO_API_RESOURCE } from '$app/env/private';
import { fail, type RequestEvent } from '@sveltejs/kit';

/** An error the gateway returned, with the gRPC code name and message. */
export class ApiError extends Error {
	constructor(
		readonly status: number,
		readonly code: number,
		message: string
	) {
		super(message);
	}
}

type Init = { method?: 'GET' | 'POST' | 'PUT' | 'PATCH' | 'DELETE'; body?: unknown };

/**
 * Calls the Envoy gateway from the server. Signed-in users' calls carry
 * their access token for the Golan API resource; anonymous calls only reach
 * /api/public/*.
 */
export async function api<T>(event: RequestEvent, path: string, init: Init = {}): Promise<T> {
	if (DEV_MOCK) return (await import('./mock.ts')).mockApi(event, path, init) as Promise<T>;
	const headers: Record<string, string> = { accept: 'application/json' };
	if (await event.locals.logtoClient.isAuthenticated()) {
		headers.authorization = `Bearer ${await event.locals.logtoClient.getAccessToken(LOGTO_API_RESOURCE)}`;
	}
	if (init.body !== undefined) headers['content-type'] = 'application/json';
	const res = await fetch(API_URL + path, {
		method: init.method ?? 'GET',
		headers,
		body: init.body === undefined ? undefined : JSON.stringify(init.body),
		signal: AbortSignal.timeout(10_000)
	});
	const text = await res.text();
	const data = text ? JSON.parse(text) : {};
	if (!res.ok) {
		throw new ApiError(res.status, data.code ?? 0, data.message ?? res.statusText);
	}
	return data as T;
}

/** Turns an ApiError into a message a person can act on. */
export function friendly(err: unknown): string {
	if (!(err instanceof ApiError)) throw err;
	if (err.status === 401) return 'Sesi Anda berakhir. Silakan masuk lagi.';
	if (err.status === 403) return 'Anda tidak punya akses untuk tindakan ini.';
	if (err.status === 429) return 'Terlalu banyak permintaan. Coba lagi sebentar lagi.';
	if (err.status >= 500) return 'Layanan sedang bermasalah. Coba lagi sebentar lagi.';
	return err.message;
}

/**
 * Wraps a form action: runs fn with the posted form and turns an API error
 * into { error } for the page. A thrown string is a validation message.
 */
export function formAction(fn: (f: FormData, event: RequestEvent) => Promise<unknown>, ok?: string) {
	return async (event: RequestEvent) => {
		const f = await event.request.formData();
		try {
			await fn(f, event);
			return { ok: ok ?? true };
		} catch (e) {
			return fail(400, { error: typeof e === 'string' ? e : friendly(e) });
		}
	};
}
