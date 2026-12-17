<script lang="ts">
	import QRCode from 'qrcode';
	import { importKey, payload, STEP_MS } from './ticketqr';
	/**
	 * The holder's pass: a QR redrawn every 30 s on server time (offsetMs =
	 * server − device clock), shared by the web ticket page and the app. The
	 * moving ring shows staff at a glance that the code is live, not a
	 * screenshot. initial is a first QR drawn by the server, for no-JS.
	 */
	let { ticketId, qrKey, code, offsetMs = 0, initial = '' }: { ticketId: string; qrKey: string; code: string; offsetMs?: number; initial?: string } = $props();

	let live = $state('');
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
	<div class="ring">
		<div class="qr" role="img" aria-label="QR tiket {code}">{@html qr}</div>
	</div>
	<p class="code">{code}</p>
	<p class="hint">QR berganti tiap 30 detik, jadi tangkapan layar tidak bisa dipakai. Tunjukkan layar ini di pintu masuk dan naikkan kecerahan layar.</p>
</div>

<style>
	.pass { text-align: center; }
	/* A slowly turning border: hard to fake in a still image. */
	.ring {
		width: min(316px, 100%); margin-inline: auto; padding: 8px; border-radius: var(--radius);
		background: conic-gradient(from var(--turn, 0deg), var(--color-primary), var(--color-primary-soft), var(--color-primary));
		animation: turn 4s linear infinite;
	}
	.qr { background: #fff; border-radius: calc(var(--radius) - 4px); overflow: hidden; }
	.qr :global(svg) { display: block; width: 100%; height: auto; }
	.code { font-family: ui-monospace, monospace; font-size: var(--text-lg); font-weight: var(--weight-bold); letter-spacing: 0.08em; margin: var(--space-2) 0; }
	@property --turn { syntax: '<angle>'; inherits: false; initial-value: 0deg; }
	@keyframes turn { to { --turn: 360deg; } }
	@media (prefers-reduced-motion: reduce) { .ring { animation: none; } }
</style>
