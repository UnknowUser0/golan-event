// Small JSON helpers over localStorage, the app's own private storage.
export function load<T>(key: string, fallback: T): T {
	try {
		const v = localStorage.getItem(key);
		return v === null ? fallback : (JSON.parse(v) as T);
	} catch {
		return fallback; // corrupt entry: start over rather than crash a gate
	}
}

export function save(key: string, value: unknown) {
	localStorage.setItem(key, JSON.stringify(value));
}

/** Removes every key with this prefix. */
export function clear(prefix: string) {
	for (const k of Object.keys(localStorage)) if (k.startsWith(prefix)) localStorage.removeItem(k);
}
