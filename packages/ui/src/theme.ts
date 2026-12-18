// Light/dark switch. The first paint is set by the inline script in app.html;
// this module flips it: to night with fireworks, back to day with a circular reveal.
import { fireworks } from './fireworks';
export type Theme = 'light' | 'dark';
const KEY = 'golan-theme';
const META: Record<Theme, string> = { light: '#F7F8FC', dark: '#0A0E26' };

export const currentTheme = (): Theme => (document.documentElement.dataset.theme === 'dark' ? 'dark' : 'light');

export function applyTheme(t: Theme) {
	document.documentElement.dataset.theme = t;
	try { localStorage.setItem(KEY, t); } catch { /* private mode: the choice just isn't remembered */ }
	document.querySelector('meta[name="theme-color"]')?.setAttribute('content', META[t]);
}

/** The new theme grows as a circle from (x, y) over `ms`. */
async function reveal(next: Theme, x: number, y: number, ms: number) {
	const radius = Math.hypot(Math.max(x, innerWidth - x), Math.max(y, innerHeight - y));
	document.documentElement.classList.add('theming');
	const t = document.startViewTransition(() => applyTheme(next));
	try {
		await t.ready;
		document.documentElement.animate(
			{ clipPath: [`circle(0px at ${x}px ${y}px)`, `circle(${radius}px at ${x}px ${y}px)`] },
			{ duration: ms, easing: 'cubic-bezier(0.2, 0.8, 0.2, 1)', pseudoElement: '::view-transition-new(root)' }
		);
		await t.finished;
	} finally {
		document.documentElement.classList.remove('theming');
	}
}

export async function toggleTheme(from?: HTMLElement): Promise<Theme> {
	const next: Theme = currentTheme() === 'dark' ? 'light' : 'dark';
	const reduce = matchMedia('(prefers-reduced-motion: reduce)').matches;
	if (reduce) {
		applyTheme(next);
		return next;
	}
	const r = (from ?? document.body).getBoundingClientRect();
	const x = r.left + r.width / 2;
	const y = r.top + r.height / 2;
	if (next === 'dark') {
		// Night falls from the first burst. Without view transitions the show still plays.
		let turned: Promise<void> | undefined;
		const show = fireworks({ x, y }, (at) => {
			turned = 'startViewTransition' in document ? reveal(next, at.x, at.y, 800) : Promise.resolve(applyTheme(next));
		});
		await Promise.race([show, new Promise((ok) => setTimeout(ok, 700))]); // burst is at ~520 ms
		if (turned) await turned;
		else applyTheme(next); // frames paused (hidden tab): never leave the switch undone
		return next;
	}
	if (!document.startViewTransition) applyTheme(next);
	else await reveal(next, x, y, 650);
	return next;
}
