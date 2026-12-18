// Light/dark switch. The first paint is set by the inline script in app.html;
// this module flips it behind a curtain of five paper strips in the brand colours.
export type Theme = 'light' | 'dark';
const KEY = 'golan-theme';
const META: Record<Theme, string> = { light: '#F7F8FC', dark: '#0A0E26' };

export const currentTheme = (): Theme => (document.documentElement.dataset.theme === 'dark' ? 'dark' : 'light');

export function applyTheme(t: Theme) {
	document.documentElement.dataset.theme = t;
	try { localStorage.setItem(KEY, t); } catch { /* private mode: the choice just isn't remembered */ }
	document.querySelector('meta[name="theme-color"]')?.setAttribute('content', META[t]);
}

const STRIPS = ['#FF2E7E', '#F5B700', '#FF5A1F', '#1538D6', '#0E1330'];

export async function toggleTheme(): Promise<Theme> {
	const next: Theme = currentTheme() === 'dark' ? 'light' : 'dark';
	if (matchMedia('(prefers-reduced-motion: reduce)').matches) {
		applyTheme(next);
		return next;
	}
	const strips = STRIPS.map((c, i) => {
		const s = document.createElement('div');
		s.setAttribute('aria-hidden', 'true');
		s.style.cssText = `position:fixed;top:0;bottom:0;z-index:2147483000;pointer-events:none;background:${c};left:${i * 20}%;width:20.2%;transform:translateY(-101%)`;
		document.body.append(s);
		return s;
	});
	const run = (to: string[], ease: string) =>
		Promise.all(strips.map((s, i) => s.animate({ transform: to }, { duration: 340, delay: i * 70, easing: ease, fill: 'forwards' }).finished.catch(() => {})));
	try {
		await run(['translateY(-101%)', 'translateY(0)'], 'cubic-bezier(.2,.8,.2,1)');
		applyTheme(next);
		await run(['translateY(0)', 'translateY(101%)'], 'cubic-bezier(.8,0,.8,.2)');
	} finally {
		strips.forEach((s) => s.remove());
		if (currentTheme() !== next) applyTheme(next); // never leave the switch undone
	}
	return next;
}
