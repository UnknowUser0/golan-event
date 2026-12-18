<script lang="ts">
	import { onMount } from 'svelte';
	import Icon from '@golan/ui/Icon.svelte';
	import { portal } from '@golan/ui/floating';
	// A crop modal drawn by the app: drag to move, wheel or +/- to zoom, arrow keys to nudge.
	// The picked area is drawn to a canvas at exactly the size the page needs and handed back as a Blob.
	let { file, aspect, outWidth, round = false, title, onDone, onCancel }: {
		file: File; aspect: number; outWidth: number; round?: boolean; title: string; onDone: (b: Blob) => void; onCancel: () => void;
	} = $props();

	// the dialog is mounted once per picked file, so reading the prop once is intended
	// svelte-ignore state_referenced_locally
	const url = URL.createObjectURL(file);
	let img = $state<HTMLImageElement>();
	let ready = $state(false);
	let fw = $state(0);
	const fh = $derived(fw / aspect);
	let zoom = $state(1);
	let ox = $state(0);
	let oy = $state(0);
	let busy = $state(false);
	let frame = $state<HTMLDivElement>();
	let ok = $state<HTMLButtonElement>();

	// natural size is not reactive on the element, so it is copied in when the picture loads
	let nat = $state({ w: 1, h: 1 });
	const iw = $derived(nat.w);
	const ih = $derived(nat.h);
	const base = $derived(fw ? Math.max(fw / iw, fh / ih) : 1);
	const s = $derived(base * zoom);
	// The picture must always cover the frame: no empty edges in the result.
	const clamp = () => {
		const mx = Math.max(0, (iw * s - fw) / 2), my = Math.max(0, (ih * s - fh) / 2);
		ox = Math.min(mx, Math.max(-mx, ox));
		oy = Math.min(my, Math.max(-my, oy));
	};
	const setZoom = (z: number) => { zoom = Math.min(4, Math.max(1, z)); clamp(); };
	// what is drawn is always inside the allowed range, even right after the frame is resized
	const lim = $derived({ x: Math.max(0, (iw * s - fw) / 2), y: Math.max(0, (ih * s - fh) / 2) });
	const cx = $derived(Math.min(lim.x, Math.max(-lim.x, ox)));
	const cy = $derived(Math.min(lim.y, Math.max(-lim.y, oy)));

	let drag: { x: number; y: number; ox: number; oy: number } | null = null;
	const down = (e: PointerEvent) => { drag = { x: e.clientX, y: e.clientY, ox: cx, oy: cy }; (e.currentTarget as HTMLElement).setPointerCapture(e.pointerId); };
	const move = (e: PointerEvent) => { if (!drag) return; ox = drag.ox + e.clientX - drag.x; oy = drag.oy + e.clientY - drag.y; clamp(); };
	const up = () => (drag = null);
	const wheel = (e: WheelEvent) => { e.preventDefault(); setZoom(zoom * (e.deltaY < 0 ? 1.08 : 0.93)); };
	function key(e: KeyboardEvent) {
		const step = e.shiftKey ? 20 : 6;
		if (e.key === 'Escape') { e.preventDefault(); onCancel(); }
		else if (e.key === 'ArrowLeft') { ox = cx + step; clamp(); e.preventDefault(); }
		else if (e.key === 'ArrowRight') { ox = cx - step; clamp(); e.preventDefault(); }
		else if (e.key === 'ArrowUp') { oy = cy + step; clamp(); e.preventDefault(); }
		else if (e.key === 'ArrowDown') { oy = cy - step; clamp(); e.preventDefault(); }
		else if (e.key === '+' || e.key === '=') setZoom(zoom * 1.15);
		else if (e.key === '-') setZoom(zoom / 1.15);
	}

	async function done() {
		if (!img || busy) return;
		busy = true;
		const outH = Math.round(outWidth / aspect);
		const c = document.createElement('canvas');
		c.width = outWidth; c.height = outH;
		const sw = fw / s, sh = fh / s;
		const sx = iw / 2 - (fw / 2 + cx) / s, sy = ih / 2 - (fh / 2 + cy) / s;
		const g = c.getContext('2d')!;
		g.imageSmoothingQuality = 'high';
		g.drawImage(img, sx, sy, sw, sh, 0, 0, outWidth, outH);
		const blob = await new Promise<Blob | null>((r) => c.toBlob(r, 'image/webp', 0.9));
		busy = false;
		if (blob) onDone(blob);
	}
	onMount(() => { ok?.focus(); return () => URL.revokeObjectURL(url); });
</script>

<!-- svelte-ignore a11y_no_static_element_interactions -->
<div class="golan-modal crop" use:portal onkeydown={key} onpointerdown={(e) => e.target === e.currentTarget && onCancel()}>
	<div class="golan-modal-box box" role="dialog" aria-modal="true" aria-label={title}>
		<h2>{title}</h2>
		<div class="frame" class:round bind:this={frame} bind:clientWidth={fw} style:aspect-ratio={aspect}
			onpointerdown={down} onpointermove={move} onpointerup={up} onpointercancel={up} onwheel={wheel} role="img" aria-label="Geser untuk memilih bagian gambar">
			<img bind:this={img} src={url} alt="" draggable="false" onload={() => { nat = { w: img!.naturalWidth, h: img!.naturalHeight }; ready = true; }}
				style:width="{iw * s}px" style:height="{ih * s}px" style:transform="translate(calc(-50% + {cx}px), calc(-50% + {cy}px))" />
		</div>
		<p class="hint">Geser gambar, lalu atur zoom. Bisa juga pakai roda mouse atau tombol panah.</p>
		<div class="zoom">
			<button type="button" class="z" aria-label="Perkecil" disabled={zoom <= 1} onclick={() => setZoom(zoom / 1.2)}><Icon name="minus" size={18} /></button>
			<div class="track" aria-hidden="true"><span style:transform="scaleX({(zoom - 1) / 3})"></span></div>
			<button type="button" class="z" aria-label="Perbesar" disabled={zoom >= 4} onclick={() => setZoom(zoom * 1.2)}><Icon name="plus" size={18} /></button>
		</div>
		<div class="golan-modal-act">
			<button type="button" class="btn ghost" onclick={onCancel}>Batal</button>
			<button type="button" class="btn" bind:this={ok} disabled={!ready || busy} onclick={done}>{busy ? 'Memproses…' : 'Pakai'}</button>
		</div>
	</div>
</div>

<style>
	.box { width: min(34rem, 100%); display: grid; gap: var(--space-3); }
	h2 { margin: 0; font-size: var(--text-lg); }
	.box .hint { margin: 0; font-size: var(--text-xs); color: var(--color-text-muted); }
	.frame { position: relative; width: 100%; overflow: hidden; border-radius: 16px; background: #000; cursor: grab; touch-action: none; user-select: none; border: 2px solid var(--color-text); }
	.frame:active { cursor: grabbing; }
	.frame img { position: absolute; left: 50%; top: 50%; max-width: none; pointer-events: none; will-change: transform; }
	/* the round mask for a profile photo: everything outside the circle is dimmed */
	.frame.round::after { content: ''; position: absolute; inset: 0; background: radial-gradient(circle closest-side at center, transparent calc(100% - 1px), rgb(0 0 0 / 0.55) 100%); pointer-events: none; }
	.zoom { display: flex; align-items: center; gap: var(--space-3); }
	.z { flex: none; width: 44px; height: 44px; display: grid; place-items: center; border-radius: 50%; border: 1.5px solid var(--color-border); background: var(--color-bg); color: var(--color-text); cursor: pointer; }
	.z:disabled { opacity: 0.4; cursor: not-allowed; }
	.track { flex: 1; height: 8px; border-radius: 999px; background: var(--color-border); overflow: hidden; }
	.track span { display: block; height: 100%; width: 100%; background: var(--kuning); transform-origin: left; transition: transform 0.15s var(--ease-out); }
</style>
