<script lang="ts">
	import { enhance } from '$app/forms';
	import { invalidateAll } from '$app/navigation';
	import { Centrifuge } from 'centrifuge';
	import Metric from '@golan/ui/Metric.svelte';
	import { formatTime } from '@golan/ui/format';
	import type { ScanResult } from '@golan/ui/types';
	let { data, form } = $props();
	const ev = $derived(data.ev);
	const st = $derived(data.stats);
	const tz = $derived(ev.timezone || 'Asia/Jakarta');
	const n = (v?: string) => Number(v ?? 0);

	// What the gate staff sees: one word to act on, then the detail.
	const labels: Record<ScanResult, { text: string; hint: string; ok: boolean }> = {
		SCAN_RESULT_ADMITTED: { text: 'Silakan masuk', hint: '', ok: true },
		SCAN_RESULT_ALREADY_USED: { text: 'Sudah dipakai', hint: 'Tiket ini sudah masuk sebelumnya.', ok: false },
		SCAN_RESULT_INVALID: { text: 'QR tidak dikenal', hint: 'Bukan tiket acara ini atau QR palsu.', ok: false },
		SCAN_RESULT_EXPIRED_QR: { text: 'QR kedaluwarsa', hint: 'Kemungkinan tangkapan layar. Minta buka tiket langsung di aplikasi atau web.', ok: false },
		SCAN_RESULT_WRONG_EVENT: { text: 'Acara lain', hint: 'Tiket ini untuk acara yang berbeda.', ok: false },
		SCAN_RESULT_WRONG_DAY: { text: 'Hari lain', hint: 'Tiket ini berlaku untuk hari yang berbeda.', ok: false },
		SCAN_RESULT_VOID: { text: 'Tiket batal', hint: 'Tiket sudah dibatalkan atau dananya dikembalikan.', ok: false },
		SCAN_RESULT_TRANSFER_PENDING: { text: 'Sedang dikirim', hint: 'Pemegang perlu menyelesaikan atau membatalkan pengiriman tiket dulu.', ok: false }
	};

	// Device name shows on the dashboard so the organizer knows which gate
	// scanned what. Kept in this browser only.
	let device = $state('');
	$effect(() => {
		device = localStorage.getItem('golan-gate-device') ?? '';
	});
	const saveDevice = () => localStorage.setItem('golan-gate-device', device);

	let payloadInput: HTMLInputElement;
	let scanForm: HTMLFormElement;
	let busy = $state(false);
	const submit = (text: string) => {
		if (busy) return;
		payloadInput.value = text;
		scanForm.requestSubmit();
	};

	// Live numbers: every scan pushes a tiny "something changed" message;
	// we refetch at most once a second however busy the gates are.
	$effect(() => {
		if (!st.realtimeToken || !st.realtimeChannel) return;
		const c = new Centrifuge(data.realtimeUrl, { token: st.realtimeToken });
		const sub = c.newSubscription(st.realtimeChannel, { token: st.realtimeSubscriptionToken });
		let pending: ReturnType<typeof setTimeout> | undefined;
		sub.on('publication', () => {
			pending ??= setTimeout(async () => {
				await invalidateAll();
				pending = undefined;
			}, 1_000);
		});
		sub.subscribe();
		c.connect();
		return () => {
			clearTimeout(pending);
			c.disconnect();
		};
	});

	// Camera scanning where the browser has BarcodeDetector (Chrome on
	// Android). Elsewhere a USB/Bluetooth scanner or typing the payload works;
	// the mobile app (Phase 7) adds offline scanning.
	type Detector = { detect(src: HTMLVideoElement): Promise<{ rawValue: string }[]> };
	const hasDetector = typeof window !== 'undefined' && 'BarcodeDetector' in window;
	let video: HTMLVideoElement | undefined = $state();
	let camera = $state(false);
	let cameraError = $state('');
	$effect(() => {
		if (!camera || !video) return;
		let stream: MediaStream | undefined;
		let timer: ReturnType<typeof setInterval>;
		let last = { text: '', at: 0 };
		const detector = new (window as unknown as { BarcodeDetector: new (o: object) => Detector }).BarcodeDetector({ formats: ['qr_code'] });
		navigator.mediaDevices
			.getUserMedia({ video: { facingMode: 'environment' } })
			.then((s) => {
				stream = s;
				video!.srcObject = s;
				return video!.play();
			})
			.then(() => {
				timer = setInterval(async () => {
					const [code] = await detector.detect(video!).catch(() => []);
					// The same QR stays in front of the camera for a while:
					// send it once, not once per frame.
					if (!code || (code.rawValue === last.text && Date.now() - last.at < 4_000)) return;
					last = { text: code.rawValue, at: Date.now() };
					submit(code.rawValue);
				}, 250);
			})
			.catch(() => {
				cameraError = 'Kamera tidak bisa dibuka. Izinkan akses kamera atau pakai pemindai.';
				camera = false;
			});
		return () => {
			clearInterval(timer);
			stream?.getTracks().forEach((t) => t.stop());
		};
	});

	const result = $derived(form && 'scan' in form && form.scan ? form.scan : null);
	const label = $derived(result ? labels[result.result] : null);
	$effect(() => {
		if (label && !label.ok) navigator.vibrate?.(300);
	});
</script>

<svelte:head><title>Check-in: {ev.title}</title></svelte:head>

<div class="row head">
	<h1>Check-in</h1>
	<a class="btn ghost" href="/penyelenggara/{ev.organizationId}/acara/{ev.id}">Kembali ke acara</a>
</div>
<p class="muted">{ev.title}</p>

<div class="grid">
	<section class="card stack" aria-labelledby="scan-h">
		<h2 id="scan-h">Pindai tiket</h2>
		<div class="field">
			<label for="device">Nama perangkat atau pintu</label>
			<input id="device" bind:value={device} onchange={saveDevice} maxlength="60" placeholder="Pintu A, HP Rina" />
		</div>
		{#if hasDetector}
			{#if camera}
				<!-- svelte-ignore a11y_media_has_caption -->
				<video bind:this={video} playsinline muted class="cam"></video>
				<button class="btn ghost" type="button" onclick={() => (camera = false)}>Matikan kamera</button>
			{:else}
				<button class="btn" type="button" onclick={() => { cameraError = ''; camera = true; }}>Pindai dengan kamera</button>
			{/if}
		{/if}
		{#if cameraError}<p class="alert error" role="alert">{cameraError}</p>{/if}
		<form
			method="POST"
			action="?/scan"
			class="stack"
			bind:this={scanForm}
			use:enhance={() => {
				busy = true;
				return async ({ update }) => {
					await update({ reset: true, invalidateAll: false });
					busy = false;
					payloadInput.focus();
				};
			}}
		>
			<input type="hidden" name="device" value={device} />
			<div class="field">
				<label for="payload">Isi QR</label>
				<!-- Hardware scanners type the QR and press Enter, so this field submits on its own. -->
				<input id="payload" name="payload" bind:this={payloadInput} maxlength="512" autocomplete="off" autocapitalize="characters" spellcheck="false" placeholder="Arahkan pemindai ke sini" />
			</div>
			<button class="btn" disabled={busy}>{busy ? 'Memeriksa…' : 'Periksa'}</button>
		</form>
		<div aria-live="assertive">
			{#if form?.error}
				<p class="alert error" role="alert">{form.error}</p>
			{:else if result && label}
				<div class="verdict {label.ok ? 'ok' : 'no'}">
					<strong>{label.text}</strong>
					{#if result.ticket}<span>{result.ticket.holderName} · {result.ticket.tierName}</span>{/if}
					{#if label.hint}<span>{label.hint}</span>{/if}
					{#if result.firstCheckedInAt}<span>Masuk pertama kali {formatTime(result.firstCheckedInAt, tz)}</span>{/if}
				</div>
			{/if}
		</div>
	</section>

	<section class="card stack" aria-labelledby="live-h">
		<h2 id="live-h">Kehadiran</h2>
		<div class="metrics m2">
			<Metric icon="check" label="Sudah masuk" value="{n(st.checkedIn)} / {n(st.tickets)}" />
			<Metric icon="x" label="Ditolak" value={n(st.rejected)} />
		</div>
		{#each st.tiers ?? [] as t (t.tierName)}
			<div>
				<p class="row spread"><span>{t.tierName}</span><span>{n(t.checkedIn)} / {n(t.tickets)}</span></p>
				<div class="meter" role="progressbar" aria-label="{t.tierName} sudah masuk" aria-valuemin="0" aria-valuemax={n(t.tickets)} aria-valuenow={n(t.checkedIn)}><span style="transform: scaleX({n(t.checkedIn) / Math.max(1, n(t.tickets))})"></span></div>
			</div>
		{/each}
		<h3>Pindaian terakhir</h3>
		{#if st.recent?.length}
			<ul class="recent">
				{#each st.recent as s, i (i)}
					<li>
						<span class="badge {s.result === 'SCAN_RESULT_ADMITTED' ? 'good' : 'urgent'}">{labels[s.result]?.text ?? s.result}</span>
						{s.holderName || 'Tidak dikenal'}
						<span class="muted">· {formatTime(s.at, tz)}{s.deviceId ? ` · ${s.deviceId}` : ''}{s.offline ? ' · luring' : ''}</span>
					</li>
				{/each}
			</ul>
		{:else}
			<p class="muted">Belum ada pindaian.</p>
		{/if}
	</section>
</div>

<style>
	.grid { display: grid; gap: var(--space-4); grid-template-columns: repeat(auto-fit, minmax(18rem, 1fr)); align-items: start; }
	.cam { width: 100%; border-radius: var(--radius); background: #000; aspect-ratio: 1; object-fit: cover; }
	.verdict { display: flex; flex-direction: column; gap: var(--space-1); padding: var(--space-5, 1.5rem); border: 2px solid var(--color-text); border-radius: 18px; box-shadow: 4px 5px 0 var(--color-text); text-align: center; animation: land 0.35s var(--ease-out); }
	@keyframes land { from { scale: 0.92; opacity: 0; } }
	@media (prefers-reduced-motion: reduce) { .verdict { animation: none; } }
	.verdict strong { font-size: var(--text-2xl, 2rem); line-height: 1.1; }
	.verdict.ok { background: var(--kuning); color: var(--tinta); }
	.verdict.no { background: var(--merah-muda); color: var(--tinta); }
	.recent { list-style: none; padding: 0; margin: 0; display: grid; gap: var(--space-2); }
	.recent li { padding: var(--space-2) var(--space-3); border: 2px solid var(--color-border); border-radius: 12px; }
	.cam { border: 2px solid var(--color-text); }
</style>
