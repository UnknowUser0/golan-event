// App-wide toasts: toast.ok('Tersimpan.'), toast.error(...), toast.warn(...).
// Mounted once by Toaster.svelte; usable from any page or from the mobile app.
export type Kind = 'ok' | 'error' | 'warn';
export type Toast = { id: number; kind: Kind; text: string };

const MAX = 3;
let n = 0;
export const toasts = $state<Toast[]>([]);

export const dismiss = (id: number) => {
	const i = toasts.findIndex((t) => t.id === id);
	if (i >= 0) toasts.splice(i, 1);
};

function show(kind: Kind, text: string) {
	if (!text) return;
	// the same message twice in a row is one toast, not a stack of them
	if (toasts.some((t) => t.kind === kind && t.text === text)) return;
	toasts.push({ id: ++n, kind, text });
	while (toasts.length > MAX) toasts.shift();
}

export const toast = {
	ok: (text: string) => show('ok', text),
	error: (text: string) => show('error', text),
	warn: (text: string) => show('warn', text)
};
