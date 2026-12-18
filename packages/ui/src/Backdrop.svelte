<script lang="ts">
	import { onMount } from 'svelte';
	// The page behind everything: colour washes, a dotted-paper tile and a few
	// scrapbook shapes. It sits in one fixed layer (never repaints on scroll);
	// the shapes move with the pointer and, slower, with the scroll. Both are
	// transform-only, and both stop for prefers-reduced-motion.
	onMount(() => {
		if (matchMedia('(prefers-reduced-motion: reduce)').matches || !matchMedia('(pointer: fine)').matches) return;
		const root = document.documentElement;
		let raf = 0;
		let x = 0;
		let y = 0;
		const apply = () => {
			raf = 0;
			root.style.setProperty('--mx', String(x));
			root.style.setProperty('--my', String(y));
		};
		const move = (e: PointerEvent) => {
			x = e.clientX / innerWidth - 0.5;
			y = e.clientY / innerHeight - 0.5;
			raf ||= requestAnimationFrame(apply);
		};
		addEventListener('pointermove', move, { passive: true });
		return () => { removeEventListener('pointermove', move); cancelAnimationFrame(raf); };
	});
	// k: pointer travel in px, s: scroll travel in px, t: seconds per float loop
	const shapes = [
		{ id: 'ring', x: '6%', y: '14%', k: 46, s: -120, t: 14, w: 96 },
		{ id: 'sun', x: '90%', y: '10%', k: -34, s: 180, t: 11, w: 64 },
		{ id: 'bars', x: '82%', y: '48%', k: 58, s: -220, t: 16, w: 120 },
		{ id: 'plus', x: '4%', y: '58%', k: -52, s: 140, t: 10, w: 56 },
		{ id: 'zig', x: '46%', y: '88%', k: 40, s: -160, t: 13, w: 140 },
		{ id: 'star', x: '30%', y: '6%', k: -28, s: 120, t: 12, w: 52 },
		{ id: 'dot', x: '70%', y: '80%', k: 30, s: -90, t: 9, w: 40 }
	];
</script>

<div class="back" aria-hidden="true">
	{#each shapes as s (s.id)}
		<div class="p" style="left:{s.x};top:{s.y};--k:{s.k};--s:{s.s}px;--t:{s.t}s;width:{s.w}px">
			<div class="s"><div class="f {s.id}">
				{#if s.id === 'ring'}<svg viewBox="0 0 100 100"><circle cx="50" cy="50" r="40" fill="none" stroke="var(--merah-muda)" stroke-width="14" /></svg>
				{:else if s.id === 'sun'}<svg viewBox="0 0 100 100"><circle cx="50" cy="50" r="46" fill="var(--kuning)" /></svg>
				{:else if s.id === 'bars'}<svg viewBox="0 0 120 100"><g fill="var(--biru)"><rect x="0" y="40" width="14" height="60" rx="7" /><rect x="24" y="20" width="14" height="80" rx="7" /><rect x="48" y="0" width="14" height="100" rx="7" /><rect x="72" y="26" width="14" height="74" rx="7" /><rect x="96" y="50" width="14" height="50" rx="7" /></g></svg>
				{:else if s.id === 'plus'}<svg viewBox="0 0 100 100"><path d="M50 8v84M8 50h84" stroke="var(--oranye)" stroke-width="18" stroke-linecap="round" /></svg>
				{:else if s.id === 'zig'}<svg viewBox="0 0 140 40"><path d="M6 30 28 8l22 22 22-22 22 22 22-22 12 14" fill="none" stroke="var(--color-text)" stroke-width="7" stroke-linecap="round" stroke-linejoin="round" /></svg>
				{:else if s.id === 'star'}<svg viewBox="0 0 100 100"><path d="M50 4 62 38l34 12-34 12-12 34-12-34L4 50l34-12z" fill="var(--merah-muda)" /></svg>
				{:else}<svg viewBox="0 0 100 100"><circle cx="50" cy="50" r="44" fill="var(--oranye)" /></svg>{/if}
			</div></div>
		</div>
	{/each}
	<!-- night only: a few twinkling stars -->
	<i class="twinkle" style="left:18%;top:30%;--d:0s"></i><i class="twinkle" style="left:62%;top:22%;--d:1.1s"></i><i class="twinkle" style="left:88%;top:68%;--d:2.2s"></i>
	<i class="twinkle" style="left:40%;top:70%;--d:0.6s"></i><i class="twinkle" style="left:8%;top:84%;--d:1.7s"></i><i class="twinkle" style="left:74%;top:40%;--d:2.8s"></i>
</div>
<div class="progress" aria-hidden="true"></div>

<style>
	.back {
		position: fixed; inset: 0; z-index: -1; overflow: hidden; pointer-events: none;
		background:
			radial-gradient(60vmax 50vmax at 100% 0%, color-mix(in srgb, var(--merah-muda) 16%, transparent), transparent 70%),
			radial-gradient(55vmax 45vmax at 0% 100%, color-mix(in srgb, var(--biru) 15%, transparent), transparent 70%),
			radial-gradient(40vmax 35vmax at 50% 55%, color-mix(in srgb, var(--kuning) 12%, transparent), transparent 70%),
			radial-gradient(var(--color-dot) 1.2px, transparent 1.3px) 0 0 / 24px 24px,
			var(--color-bg);
	}
	.p { position: absolute; translate: calc(var(--mx, 0) * var(--k) * 1px) calc(var(--my, 0) * var(--k) * 1px); transition: translate 0.6s var(--ease-out); }
	.s, .f { width: 100%; }
	.f svg { display: block; width: 100%; height: auto; opacity: 0.34; }
	.f { animation: golan-float var(--t) ease-in-out infinite alternate; }
	.f.ring, .f.star, .f.plus { animation-name: golan-float-spin; }
	@keyframes golan-float { from { transform: translateY(-10px) rotate(-3deg); } to { transform: translateY(12px) rotate(4deg); } }
	@keyframes golan-float-spin { from { transform: translateY(-8px) rotate(0deg); } to { transform: translateY(10px) rotate(24deg); } }
	@supports (animation-timeline: scroll()) {
		.s { animation: golan-scroll linear both; animation-timeline: scroll(root); }
		@keyframes golan-scroll { to { transform: translateY(var(--s)); } }
		.progress { animation: golan-progress linear both; animation-timeline: scroll(root); }
		@keyframes golan-progress { from { scale: 0 1; } to { scale: 1 1; } }
	}
	.progress { position: fixed; top: 0; left: 0; right: 0; height: 4px; z-index: 40; transform-origin: 0 50%; pointer-events: none; background: linear-gradient(90deg, var(--biru), var(--merah-muda), var(--oranye), var(--kuning)); scale: 0 1; }
	.twinkle { display: none; position: absolute; width: 4px; height: 4px; border-radius: 50%; background: #fff; animation: golan-twinkle 3.2s ease-in-out var(--d) infinite; }
	@keyframes golan-twinkle { 0%, 100% { opacity: 0.15; scale: 0.6; } 50% { opacity: 1; scale: 1.4; } }
	:global(:root[data-theme='dark']) .twinkle { display: block; }
	:global(:root[data-theme='dark']) .f svg { opacity: 0.24; }
	@media (max-width: 720px) { .p:nth-child(n + 5) { display: none; } }
	@media (prefers-reduced-motion: reduce) { .f, .twinkle { animation: none; } .p { transition: none; } .progress { display: none; } }
</style>
