// Scroll reveal: elements below the fold fade and rise once as they enter.
// Hidden only after hydration, and only if not already on screen, so nothing
// flashes or stays invisible without JS. Honours prefers-reduced-motion.
export function reveal(node: HTMLElement, opts: { delay?: number } = {}) {
	if (matchMedia('(prefers-reduced-motion: reduce)').matches || !('IntersectionObserver' in window)) return;
	if (node.getBoundingClientRect().top < innerHeight * 0.92) return;
	node.setAttribute('data-reveal', '');
	if (opts.delay) node.style.setProperty('--d', `${opts.delay}ms`);
	const io = new IntersectionObserver(
		([e]) => {
			if (e.isIntersecting) {
				node.classList.add('in');
				io.disconnect();
			}
		},
		{ threshold: 0.12, rootMargin: '0px 0px -6% 0px' }
	);
	io.observe(node);
	return { destroy: () => io.disconnect() };
}
