// Scroll reveal: elements below the fold fade and rise once as they enter.
// Hidden only after hydration, and only if not already on screen, so nothing
// flashes or stays invisible without JS. One shared IntersectionObserver serves
// every element (cheap), and each is released after it has shown once.
// Honours prefers-reduced-motion.
let io: IntersectionObserver | undefined;

function observer() {
	return (io ??= new IntersectionObserver(
		(entries) => {
			for (const e of entries) {
				if (!e.isIntersecting) continue;
				e.target.classList.add('in');
				io!.unobserve(e.target);
			}
		},
		{ threshold: 0.12, rootMargin: '0px 0px -6% 0px' }
	));
}

export function reveal(node: HTMLElement, opts: { delay?: number } = {}) {
	if (matchMedia('(prefers-reduced-motion: reduce)').matches || !('IntersectionObserver' in window)) return;
	if (node.getBoundingClientRect().top < innerHeight * 0.92) return;
	node.setAttribute('data-reveal', '');
	if (opts.delay) node.style.setProperty('--d', `${opts.delay}ms`);
	observer().observe(node);
	return { destroy: () => { observer().unobserve(node); } };
}

/** Counts a number up from 0 the first time it is on screen. The final value is already in the markup, so no-JS and reduced motion just show it. */
export function countup(node: HTMLElement, to: number) {
	if (matchMedia('(prefers-reduced-motion: reduce)').matches || !('IntersectionObserver' in window)) return;
	const fmt = new Intl.NumberFormat('id-ID');
	const io = new IntersectionObserver(([e]) => {
		if (!e.isIntersecting) return;
		io.disconnect();
		const t0 = performance.now();
		const tick = (now: number) => {
			const p = Math.min(1, (now - t0) / 900);
			node.textContent = fmt.format(Math.round(to * (1 - (1 - p) ** 3)));
			if (p < 1) requestAnimationFrame(tick);
		};
		requestAnimationFrame(tick);
	});
	io.observe(node);
	return { destroy: () => io.disconnect() };
}

/**
 * Blocks below the fold of a freshly shown page reveal as they scroll into view.
 * Blocks already on screen are left alone on purpose: hiding them after they have
 * painted makes the page blink, and the page-change view transition already animates them.
 * Only opacity and transform move, so it stays on the compositor.
 */
export function stagger(root: HTMLElement) {
	if (matchMedia('(prefers-reduced-motion: reduce)').matches || !('IntersectionObserver' in window)) return;
	// pages that already choreograph themselves (hero words, own reveals) are left alone
	if (root.querySelector('.words, .enter, [data-reveal]')) return;
	const edge = innerHeight * 1.05;
	let i = 0;
	for (const el of root.children) {
		if (!(el instanceof HTMLElement) || el.getBoundingClientRect().top < edge) continue;
		el.style.setProperty('--d', `${Math.min(i++, 3) * 80}ms`);
		el.setAttribute('data-reveal', '');
		observer().observe(el);
	}
}

/**
 * Svelte transition for anything that pops open (menus, dropdowns, pickers): it fades and
 * settles from a small offset and scale, and does the same in reverse on close, so closing
 * is no longer abrupt. Runs as CSS keyframes (opacity and transform only), so it stays smooth.
 */
export function pop(_node: Element, { y = -8, duration = 260 }: { y?: number; duration?: number } = {}) {
	const still = typeof matchMedia === 'function' && matchMedia('(prefers-reduced-motion: reduce)').matches;
	return {
		duration: still ? 0 : duration,
		easing: (t: number) => 1 - (1 - t) ** 3,
		css: (t: number, u: number) => `opacity: ${t}; transform: translateY(${u * y}px) scale(${0.95 + 0.05 * t}); transform-origin: top center;`
	};
}
