<script lang="ts">
	import QRCode from 'qrcode';
	import { invalidateAll } from '$app/navigation';
	import { formatDate, formatTime } from '#lib/format.ts';
	import { importKey, payload, STEP_MS } from '#lib/ticketqr.ts';
	let { data, form } = $props();
	const t = $derived(data.t);

	// Redraw the QR every step on server time (the offset fixes a phone
	// with a wrong clock). Coming back to the tab reloads, so a ticket that
	// was used or sent away meanwhile stops showing a code.
	let live = $state('');
	const qr = $derived(live || data.qr);
	$effect(() => {
		if (!data.qrKey) return;
		const offset = Date.parse(data.serverTime) - Date.now();
		let timer: ReturnType<typeof setTimeout>;
		let stop = false;
		const draw = async (key: CryptoKey) => {
			const now = Date.now() + offset;
			const svg = await QRCode.toString(await payload(key, t.id, now), {
				type: 'svg', margin: 2, errorCorrectionLevel: 'M', color: { dark: '#1E2433', light: '#FFFFFF' }
			});
			if (stop) return;
			live = svg;
			timer = setTimeout(() => draw(key), STEP_MS - (now % STEP_MS) + 50);
		};
		importKey(data.qrKey).then(draw);
		const onVisible = () => document.visibilityState === 'visible' && invalidateAll();
		document.addEventListener('visibilitychange', onVisible);
		return () => {
			stop = true;
			clearTimeout(timer);
			live = '';
			document.removeEventListener('visibilitychange', onVisible);
		};
	});
</script>

<svelte:head><title>{t.eventTitle} · Tiket</title></svelte:head>

<section class="stack narrow">
	<header>
		<p class="muted">{formatDate(t.eventStartsAt)}, {formatTime(t.eventStartsAt)}</p>
		<h1>{t.eventTitle}</h1>
		<p>{t.tierName} · atas nama {t.holderName}</p>
	</header>
	{#if form?.error}<p class="alert error" role="alert">{form.error}</p>{/if}
	{#if form?.ok}<p class="alert ok" role="status">{form.ok}</p>{/if}

	{#if qr}
		<div class="card pass">
			<div class="qr" role="img" aria-label="QR tiket {t.code}">{@html qr}</div>
			<p class="code">{t.code}</p>
			<p class="hint">QR berganti tiap 30 detik, jadi tangkapan layar tidak bisa dipakai. Buka halaman ini di pintu masuk dan naikkan kecerahan layar.</p>
		</div>
		<details class="card">
			<summary>Kirim tiket ke teman</summary>
			<form method="POST" action="?/transfer" class="stack">
				<div class="field">
					<label for="email">Email Google temanmu</label>
					<input id="email" name="email" type="email" required autocomplete="email" value={form?.email ?? ''} />
					<p class="hint">Tiket pindah tangan setelah dia menerimanya. Kode lamamu langsung tidak berlaku.</p>
				</div>
				<button class="btn">Kirim tiket</button>
			</form>
		</details>
	{:else if t.status === 'TICKET_STATUS_TRANSFER_PENDING'}
		<div class="card stack">
			<p>Tiket ini sedang dikirim ke <strong>{t.transferToEmail}</strong> dan menunggu diterima.</p>
			<form method="POST" action="?/cancelTransfer"><button class="btn ghost">Batalkan pengiriman</button></form>
		</div>
	{:else if t.status === 'TICKET_STATUS_USED'}
		<p class="card">Tiket ini sudah dipakai masuk. Semoga acaranya seru!</p>
	{:else}
		<p class="card">Tiket ini tidak berlaku lagi.</p>
	{/if}
</section>

<style>
	.narrow { max-width: 28rem; margin-inline: auto; }
	.pass { text-align: center; }
	.qr { width: min(300px, 100%); margin-inline: auto; }
	.qr :global(svg) { display: block; width: 100%; height: auto; }
	.code { font-family: ui-monospace, monospace; font-size: var(--text-lg); font-weight: var(--weight-bold); letter-spacing: 0.08em; margin: var(--space-2) 0; }
</style>
