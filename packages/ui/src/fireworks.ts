// Night-mode fireworks: a rocket climbs from the theme button, bursts in the
// logo colours, and the page turns dark from the burst. One canvas, at most
// ~280 particles, removed when the last spark fades (about 2 s).
const COLORS = ['#FF2E7E', '#F5B700', '#FF5A1F', '#4F7BFF', '#FFFFFF'];

type P = { x: number; y: number; vx: number; vy: number; life: number; max: number; c: string; w: number };

/**
 * Starts the show at `from` (the button). `onBurst` runs when the first burst
 * goes off, with its position; the returned promise resolves when it is over.
 */
export function fireworks(from: { x: number; y: number }, onBurst: (at: { x: number; y: number }) => void): Promise<void> {
	const cv = document.createElement('canvas');
	const dpr = Math.min(devicePixelRatio || 1, 2);
	cv.width = innerWidth * dpr;
	cv.height = innerHeight * dpr;
	// Its own view-transition layer, so the theme change underneath never freezes or hides it.
	cv.style.cssText = 'position:fixed;inset:0;width:100vw;height:100vh;z-index:2147483000;pointer-events:none;view-transition-name:golan-fw';
	cv.setAttribute('aria-hidden', 'true');
	document.body.append(cv);
	const g = cv.getContext('2d')!;
	g.scale(dpr, dpr);

	const sparks: P[] = [];
	const target = { x: innerWidth * (0.3 + Math.random() * 0.4), y: innerHeight * (0.22 + Math.random() * 0.18) };
	const climb = 520;
	const bursts = [
		{ at: climb, x: target.x, y: target.y, n: 90 },
		{ at: climb + 260, x: target.x - innerWidth * 0.22, y: target.y + innerHeight * 0.12, n: 60 },
		{ at: climb + 460, x: target.x + innerWidth * 0.24, y: target.y + innerHeight * 0.06, n: 60 }
	];
	let fired = 0;
	const burst = (x: number, y: number, n: number) => {
		const c1 = COLORS[Math.floor(Math.random() * 4)];
		const c2 = COLORS[Math.floor(Math.random() * 5)];
		for (let i = 0; i < n; i++) {
			const a = (i / n) * Math.PI * 2 + Math.random() * 0.2;
			const sp = (i % 2 ? 3 : 5.6) * (0.7 + Math.random() * 0.6);
			sparks.push({ x, y, vx: Math.cos(a) * sp, vy: Math.sin(a) * sp, life: 0, max: 55 + Math.random() * 30, c: i % 3 ? c1 : c2, w: 2.8 });
		}
	};

	return new Promise((done) => {
		const t0 = performance.now();
		let last = t0;
		const frame = (now: number) => {
			const t = now - t0;
			const k = Math.min(3, (now - last) / 16.7); // keep speed on slow frames
			last = now;
			g.clearRect(0, 0, innerWidth, innerHeight);
			g.globalCompositeOperation = 'lighter';
			// rocket: eases up from the button, leaving a short tail
			if (t < climb) {
				const p = t / climb;
				const e = 1 - (1 - p) ** 2;
				const x = from.x + (target.x - from.x) * e;
				const y = from.y + (target.y - from.y) * e;
				const x0 = from.x + (target.x - from.x) * Math.max(0, 1 - (1 - Math.max(0, p - 0.12)) ** 2);
				const y0 = from.y + (target.y - from.y) * Math.max(0, 1 - (1 - Math.max(0, p - 0.12)) ** 2);
				g.strokeStyle = '#FFE08A';
				g.lineWidth = 3;
				g.lineCap = 'round';
				g.beginPath();
				g.moveTo(x0, y0);
				g.lineTo(x, y);
				g.stroke();
			}
			while (fired < bursts.length && t >= bursts[fired].at) {
				const b = bursts[fired++];
				burst(b.x, b.y, b.n);
				if (fired === 1) onBurst({ x: b.x, y: b.y });
			}
			for (let i = sparks.length - 1; i >= 0; i--) {
				const s = sparks[i];
				const px = s.x;
				const py = s.y;
				s.vx *= 0.985 ** k;
				s.vy = s.vy * 0.985 ** k + 0.045 * k;
				s.x += s.vx * k;
				s.y += s.vy * k;
				s.life += k;
				const a = 1 - s.life / s.max;
				if (a <= 0) { sparks.splice(i, 1); continue; }
				g.globalAlpha = a;
				g.strokeStyle = s.c;
				g.lineWidth = s.w * (0.5 + a);
				g.beginPath();
				g.moveTo(px, py);
				g.lineTo(s.x, s.y);
				g.stroke();
			}
			g.globalAlpha = 1;
			if (fired < bursts.length || sparks.length) requestAnimationFrame(frame);
			else { cv.remove(); done(); }
		};
		requestAnimationFrame(frame);
	});
}
