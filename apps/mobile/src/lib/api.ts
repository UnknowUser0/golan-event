import { API_URL, LOGTO_API_RESOURCE } from './config.ts';
import { logto } from './auth.ts';

export class ApiError extends Error {
	constructor(
		public status: number,
		message: string
	) {
		super(message);
	}
}

/** Envoy's transcoder speaks proto3 JSON; errors carry {code, message}. */
export async function api<T>(path: string, init: { method?: string; body?: unknown; anonymous?: boolean } = {}): Promise<T> {
	const headers: Record<string, string> = { accept: 'application/json' };
	if (!init.anonymous && (await logto.isAuthenticated())) {
		try {
			headers.authorization = `Bearer ${await logto.getAccessToken(LOGTO_API_RESOURCE)}`;
		} catch {
			// Refresh token expired or revoked: same as the server saying 401.
			throw new ApiError(401, 'session expired');
		}
	}
	if (init.body !== undefined) headers['content-type'] = 'application/json';
	const res = await fetch(API_URL + path, {
		method: init.method ?? 'GET',
		headers,
		body: init.body === undefined ? undefined : JSON.stringify(init.body),
		signal: AbortSignal.timeout(15_000)
	});
	const text = await res.text();
	if (!res.ok) {
		let msg = text;
		try {
			msg = JSON.parse(text).message ?? text;
		} catch {
			/* not JSON: keep the text */
		}
		throw new ApiError(res.status, msg);
	}
	return (text ? JSON.parse(text) : {}) as T;
}

/** A sentence for the person, not the server's wording. */
export function friendly(e: unknown): string {
	if (e instanceof ApiError) {
		if (e.status === 401) return 'Sesi Anda berakhir. Masuk lagi dari tab Profil.';
		if (e.status === 403) return 'Anda tidak punya akses untuk ini.';
		if (e.status === 404) return 'Data tidak ditemukan.';
		if (e.status === 429) return 'Terlalu banyak permintaan. Coba lagi sebentar lagi.';
		if (e.status >= 500) return 'Layanan sedang bermasalah. Coba lagi sebentar lagi.';
		return e.message;
	}
	return 'Tidak tersambung ke server. Periksa koneksi internet Anda.';
}

/** True when the request never reached the server (offline, DNS, timeout). */
export const offline = (e: unknown) => !(e instanceof ApiError);
