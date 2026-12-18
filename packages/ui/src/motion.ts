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
