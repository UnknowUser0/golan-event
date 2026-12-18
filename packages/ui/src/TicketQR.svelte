<script lang="ts">
	import QRCode from 'qrcode';
	import { importKey, payload, STEP_MS } from './ticketqr';
	import Burst from './Burst.svelte';
	/**
	 * The holder's pass: a QR redrawn every 30 s on server time (offsetMs =
	 * server − device clock), shared by the web ticket page and the app. The
	 * moving ring shows staff at a glance that the code is live, not a
	 * screenshot. initial is a first QR drawn by the server, for no-JS.
	 */
	let { ticketId, qrKey, code, offsetMs = 0, initial = '' }: { ticketId: string; qrKey: string; code: string; offsetMs?: number; initial?: string } = $props();

	let live = $state('');
	// Bars drain over the 30 s the code stays valid, on server time.
	let lit = $state(12);
	$effect(() => {
		const tick = () => (lit = (12 * (STEP_MS - ((Date.now() + offsetMs) % STEP_MS))) / STEP_MS);
		tick();
		const id = setInterval(tick, 500);
		return () => clearInterval(id);
	});
	const qr = $derived(live || initial);
	$effect(() => {
		let timer: ReturnType<typeof setTimeout>;
		let stop = false;
		const draw = async (key: CryptoKey) => {
			const now = Date.now() + offsetMs;
			const svg = await QRCode.toString(await payload(key, ticketId, now), {
				type: 'svg', margin: 2, errorCorrectionLevel: 'M', color: { dark: '#1E2433', light: '#FFFFFF' }
			});
			if (stop) return;
			live = svg;
			timer = setTimeout(() => draw(key), STEP_MS - (now % STEP_MS) + 50);
		};
		importKey(qrKey).then(draw);
		return () => {
			stop = true;
			clearTimeout(timer);
			live = '';
		};
	});
</script>

<div class="card pass">
	<Burst {lit} size={380} label="Sisa waktu kode ini berlaku">
		<div class="qr" role="img" aria-label="QR tiket {code}">{@html qr}</div>
	</Burst>
	<p class="code">{code}</p>
	<p class="hint">QR berganti tiap 30 detik, jadi tangkapan layar tidak bisa dipakai. Tunjukkan layar ini di pintu masuk dan naikkan kecerahan layar.</p>
</div>

<style>
	.pass { text-align: center; }
	/* The QR sits inside the ring; the ring emptying shows staff the code is live, not a screenshot. */
	.qr { width: 100%; margin-inline: auto; background: #fff; border-radius: var(--radius-sm); overflow: hidden; }
	.qr :global(svg) { display: block; width: 100%; height: auto; }
	.code { font-family: var(--font-display); font-size: var(--text-lg); font-weight: var(--weight-extrabold); letter-spacing: 0.08em; margin: var(--space-2) 0; }
</style>
