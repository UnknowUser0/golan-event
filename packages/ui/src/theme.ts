// Light/dark switch. The first paint is set by the inline script in app.html;
// this module flips it with a circular reveal where the browser supports it.
export type Theme = 'light' | 'dark';
const KEY = 'golan-theme';
const META: Record<Theme, string> = { light: '#F7F8FC', dark: '#0A0E26' };

export const currentTheme = (): Theme => (document.documentElement.dataset.theme === 'dark' ? 'dark' : 'light');

export function applyTheme(t: Theme) {
	document.documentElement.dataset.theme = t;
	try { localStorage.setItem(KEY, t); } catch { /* private mode: the choice just isn't remembered */ }
	document.querySelector('meta[name="theme-color"]')?.setAttribute('content', META[t]);
}

export async function toggleTheme(from?: HTMLElement): Promise<Theme> {
	const next: Theme = currentTheme() === 'dark' ? 'light' : 'dark';
	const reduce = matchMedia('(prefers-reduced-motion: reduce)').matches;
	if (!document.startViewTransition || reduce) {
		applyTheme(next);
		return next;
	}
	const r = (from ?? document.body).getBoundingClientRect();
	const x = r.left + r.width / 2;
	const y = r.top + r.height / 2;
	const radius = Math.hypot(Math.max(x, innerWidth - x), Math.max(y, innerHeight - y));
	document.documentElement.classList.add('theming');
	const t = document.startViewTransition(() => applyTheme(next));
	try {
		await t.ready;
		document.documentElement.animate(
			{ clipPath: [`circle(0px at ${x}px ${y}px)`, `circle(${radius}px at ${x}px ${y}px)`] },
			{ duration: 650, easing: 'cubic-bezier(0.2, 0.8, 0.2, 1)', pseudoElement: '::view-transition-new(root)' }
		);
		await t.finished;
	} finally {
		document.documentElement.classList.remove('theming');
	}
	return next;
}
