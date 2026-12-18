// Input guards: a field only accepts what it is for. Declare it in markup,
//   <input data-filter="phone" maxlength="16">
// and call installInputGuards() once per app. Typing, pasting and drops are all
// cleaned; type=number fields also refuse e, +, - and decimals unless they need them.
export const FILTERS: Record<string, { keep: RegExp; max: number; map?: (s: string) => string }> = {
	phone: { keep: /[0-9+]/, max: 16 },
	digits: { keep: /[0-9]/, max: 20 },
	money: { keep: /[0-9]/, max: 12 },
	percent: { keep: /[0-9.,]/, max: 5 },
	name: { keep: /[\p{L}\p{M} .'-]/u, max: 80 },
	code: { keep: /[A-Za-z0-9_-]/, max: 32, map: (s) => s.toUpperCase() },
	slug: { keep: /[a-z0-9-]/, max: 40, map: (s) => s.toLowerCase() },
	id: { keep: /[A-Za-z0-9_-]/, max: 64 },
	bank: { keep: /[a-z0-9_]/, max: 16, map: (s) => s.toLowerCase() }
};
const DEFAULT_MAX = 200;

/** Clean a value for a filter kind. A phone number's "+" is only valid first; percent allows one separator. */
export function sanitize(kind: string, value: string, max?: number): string {
	const f = FILTERS[kind];
	if (!f) return value.slice(0, max ?? DEFAULT_MAX);
	let out = [...(f.map ? f.map(value) : value)].filter((c) => f.keep.test(c)).join('');
	if (kind === 'phone') out = out.replace(/(?!^)\+/g, '');
	if (kind === 'percent') {
		let seen = false;
		out = [...out].filter((c) => (c === '.' || c === ',' ? (seen ? false : (seen = true)) : true)).join('');
	}
	return out.slice(0, max ?? f.max);
}

function limit(el: HTMLInputElement | HTMLTextAreaElement) {
	const n = Number(el.getAttribute('maxlength'));
	return n > 0 ? n : undefined;
}
function numberKind(el: HTMLInputElement) {
	const min = el.getAttribute('min');
	const step = el.getAttribute('step');
	const signed = min !== null && Number(min) < 0;
	const decimal = !!step && step !== 'any' ? !Number.isInteger(Number(step)) : step === 'any';
	return { signed, decimal };
}

/** Browser validation bubbles are native UI: show the message under the field instead. */
function installValidation(root: Document): () => void {
	const text = (el: HTMLInputElement | HTMLTextAreaElement | HTMLSelectElement) => {
		const v = el.validity;
		if (v.valueMissing) return 'Isi kolom ini.';
		if (v.typeMismatch) return el.type === 'email' ? 'Tulis alamat email yang benar.' : 'Format belum sesuai.';
		if (v.tooShort) return `Minimal ${el.getAttribute('minlength')} karakter.`;
		if (v.patternMismatch) return el.title || 'Format belum sesuai.';
		return 'Isian belum benar.';
	};
	const clear = (e: Event) => {
		const el = e.target as HTMLElement;
		if (el.getAttribute?.('aria-invalid') !== 'true') return;
		el.removeAttribute('aria-invalid');
		(el.nextElementSibling?.classList.contains('field-error') ? el.nextElementSibling : null)?.remove();
	};
	const invalid = (e: Event) => {
		e.preventDefault();
		const el = e.target as HTMLInputElement;
		el.setAttribute('aria-invalid', 'true');
		if (!el.nextElementSibling?.classList.contains('field-error')) {
			const m = document.createElement('p');
			m.className = 'field-error';
			m.setAttribute('role', 'alert');
			el.after(m);
		}
		el.nextElementSibling!.textContent = text(el);
		// only the first bad field takes focus, like the browser would
		if (!root.querySelector('[aria-invalid="true"]:focus')) (root.querySelector('[aria-invalid="true"]') as HTMLElement | null)?.focus();
	};
	root.addEventListener('invalid', invalid, true);
	root.addEventListener('input', clear, true);
	return () => { root.removeEventListener('invalid', invalid, true); root.removeEventListener('input', clear, true); };
}

export function installInputGuards(root: Document = document): () => void {
	const offValidation = installValidation(root);
	const kindOf = (t: EventTarget | null) => (t instanceof HTMLInputElement || t instanceof HTMLTextAreaElement ? t : null);
	const onBefore = (e: Event) => {
		const ie = e as InputEvent;
		const el = kindOf(e.target);
		// Single keystrokes are refused here; pasted or multi-character text is cleaned in onInput.
		if (!el || ie.inputType?.startsWith('delete') || !ie.data || [...ie.data].length !== 1) return;
		const kind = el.dataset.filter;
		if (kind && FILTERS[kind]) {
			if (sanitize(kind, ie.data, 999) !== ie.data) return e.preventDefault();
			if (kind === 'phone' && ie.data.includes('+')) {
				// A + is valid only as the first character, and only once.
				const s = el.selectionStart ?? 0;
				const rest = el.value.slice(0, s) + el.value.slice(el.selectionEnd ?? 0);
				if (s !== 0 || rest.includes('+')) return e.preventDefault();
			}
		} else if (el instanceof HTMLInputElement && el.type === 'number') {
			const { signed, decimal } = numberKind(el);
			const ok = new RegExp(`^[0-9${signed ? '-' : ''}${decimal ? '.,' : ''}]+$`);
			if (!ok.test(ie.data)) e.preventDefault();
		}
	};
	const onInput = (e: Event) => {
		const el = kindOf(e.target);
		if (!el) return;
		const kind = el.dataset.filter;
		let v = el.value;
		let next = v;
		if (kind && FILTERS[kind]) next = sanitize(kind, v, limit(el));
		else if (el instanceof HTMLInputElement && el.type === 'number') {
			const max = el.getAttribute('max');
			if (max !== null && v !== '' && Number(v) > Number(max)) next = max;
		} else if (!limit(el) && !(el instanceof HTMLInputElement && ['checkbox', 'radio', 'file', 'range', 'color', 'date', 'datetime-local', 'time'].includes(el.type)))
			next = v.slice(0, DEFAULT_MAX * (el instanceof HTMLTextAreaElement ? 10 : 1));
		if (next !== v) el.value = next;
	};
	root.addEventListener('beforeinput', onBefore, true);
	root.addEventListener('input', onInput, true);
	return () => {
		offValidation();
		root.removeEventListener('beforeinput', onBefore, true);
		root.removeEventListener('input', onInput, true);
	};
}
