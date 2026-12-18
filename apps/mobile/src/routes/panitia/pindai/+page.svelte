<script lang="ts">
	import Icon from '@golan/ui/Icon.svelte';
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import { cancel, checkPermissions, Format, openAppSettings, requestPermissions, scan } from '@tauri-apps/plugin-barcode-scanner';
	import { notificationFeedback } from '@tauri-apps/plugin-haptics';
	import type { ScanResult } from '@golan/ui/types';
	import { friendly } from '#lib/api.ts';
	import * as gate from '#lib/gate.ts';

	const eventId = page.url.searchParams.get('event') ?? '';
	const title = page.url.searchParams.get('judul') ?? 'Check-in';

	type Shown = { ok: boolean; head: string; line: string };
	let shown = $state<Shown | null>(null);
	let admitted = $state(0);
	let queued = $state(gate.pending(eventId).length);
	let online = $state(navigator.onLine);
	let lastOffline = $state(false);
	let camera = $state<'ok' | 'denied' | 'error'>('ok');
	let cameraError = $state('');
	let running = true;

	const heads: Record<ScanResult, string> = {
		SCAN_RESULT_ADMITTED: 'Silakan masuk',
		SCAN_RESULT_ALREADY_USED: 'Sudah dipakai',
		SCAN_RESULT_INVALID: 'Tiket tidak dikenal',
		SCAN_RESULT_EXPIRED_QR: 'QR kedaluwarsa',
		SCAN_RESULT_WRONG_EVENT: 'Bukan acara ini',
		SCAN_RESULT_WRONG_DAY: 'Bukan hari ini',
		SCAN_RESULT_VOID: 'Tiket dibatalkan',
		SCAN_RESULT_TRANSFER_PENDING: 'Tiket sedang dikirim'
	};
	const hints: Partial<Record<ScanResult, string>> = {
		SCAN_RESULT_EXPIRED_QR: 'Minta pemilik membuka ulang tiket di aplikasi, lalu pindai lagi.',
		SCAN_RESULT_INVALID: 'Pastikan ini tiket Golan untuk acara ini.',
		SCAN_RESULT_TRANSFER_PENDING: 'Penerima harus menerima tiketnya dulu.'
	};

	const time = (iso?: string) => (iso ? new Date(iso).toLocaleTimeString('id-ID', { hour: '2-digit', minute: '2-digit' }) : '');

	async function handle(payload: string) {
		try {
			const r = await gate.scan(eventId, payload);
			lastOffline = r.offline;
			const ok = r.result === 'SCAN_RESULT_ADMITTED';
			if (ok) admitted++;
			const who = r.ticket ? `${r.ticket.holderName} · ${r.ticket.tierName}` : '';
			const line = r.result === 'SCAN_RESULT_ALREADY_USED' ? `${who}. Masuk pukul ${time(r.firstCheckedInAt)}.` : who || hints[r.result] || '';
			shown = { ok, head: heads[r.result] ?? 'Ditolak', line };
			notificationFeedback(ok ? 'success' : 'error').catch(() => {});
		} catch (e) {
			const none = e instanceof Error && e.message === 'no-manifest';
			shown = { ok: false, head: 'Tidak bisa memeriksa', line: none ? 'Tidak ada sinyal dan data offline belum diunduh.' : friendly(e) };
			notificationFeedback('error').catch(() => {});
		}
		queued = gate.pending(eventId).length;
	}

	async function loop() {
		let last = '';
		let lastAt = 0;
		while (running) {
			try {
				const s = await scan({ windowed: true, formats: [Format.QRCode] });
				if (!running) break;
				// The camera sees the same phone for a while: one decision per QR.
				if (s.content === last && Date.now() - lastAt < 4000) continue;
				last = s.content;
				lastAt = Date.now();
				await handle(s.content);
				await new Promise((r) => setTimeout(r, 1200)); // time to read the verdict
			} catch (e) {
				if (!running) break;
				camera = 'error';
				cameraError = friendly(e);
				return;
			}
		}
	}

	async function start() {
		let p = await checkPermissions();
		if (p !== 'granted') p = await requestPermissions();
		if (p !== 'granted') {
			camera = 'denied';
			return;
		}
		camera = 'ok';
		loop();
	}

	async function upload() {
		try {
			await gate.sync(eventId);
		} catch {
			// still offline or the server is busy: the queue stays for next time
		}
		queued = gate.pending(eventId).length;
	}

	onMount(() => {
		// Windowed scanning draws the camera behind a transparent webview.
		document.body.classList.add('scanning');
		const up = () => {
			online = true;
			upload();
		};
		const down = () => (online = false);
		addEventListener('online', up);
		addEventListener('offline', down);
		start();
		if (online && queued) upload();
		return () => {
			running = false;
			cancel().catch(() => {});
			document.body.classList.remove('scanning');
			removeEventListener('online', up);
			removeEventListener('offline', down);
		};
	});

	const isOffline = $derived(!online || lastOffline);
</script>

<div class="gate">
	<header class="bar">
		<a href="/panitia" class="close" aria-label="Selesai memindai"><Icon name="x" size={24} /></a>
		<div class="title"><strong>{title}</strong><span>{admitted} masuk dari HP ini</span></div>
		<span class="net" class:off={isOffline} role="status"><Icon name={isOffline ? 'wifi-off' : 'check'} size={14} /> {isOffline ? 'Offline' : 'Online'}{queued ? ` · ${queued} antre` : ''}</span>
	</header>

	{#if camera === 'denied'}
		<div class="panel">
			<p>Golan perlu izin kamera untuk memindai tiket.</p>
			<button class="btn" onclick={() => openAppSettings()}>Buka pengaturan</button>
		</div>
	{:else if camera === 'error'}
		<div class="panel">
			<p>Kamera tidak bisa dibuka. {cameraError}</p>
			<button class="btn" onclick={start}>Coba lagi</button>
		</div>
	{:else}
		<div class="frame" aria-hidden="true"></div>
		<p class="aim">Arahkan kamera ke QR di tiket</p>
	{/if}

	{#if shown}
		<!-- Full-screen colour: readable at arm's length in a noisy queue. -->
		<button class="verdict" class:ok={shown.ok} onclick={() => (shown = null)} aria-live="assertive">
			<span class="icon" aria-hidden="true"><Icon name={shown.ok ? 'check' : 'x'} size={96} /></span>
			<strong>{shown.head}</strong>
			{#if shown.line}<span>{shown.line}</span>{/if}
		</button>
	{/if}
</div>

<style>
	.gate { position: fixed; inset: 0; display: flex; flex-direction: column; color: #fff; padding: env(safe-area-inset-top) 0 env(safe-area-inset-bottom); }
	.bar { display: flex; align-items: center; gap: var(--space-3); padding: var(--space-3); background: rgb(0 0 0 / 0.55); }
	.close { min-width: var(--tap-min); min-height: var(--tap-min); display: grid; place-items: center; color: #fff; font-size: 1.25rem; text-decoration: none; }
	.title { flex: 1; display: flex; flex-direction: column; }
	.title span { font-size: var(--text-xs); opacity: 0.85; }
	.net { padding: 4px 10px; border-radius: 999px; background: #1f8a5b; font-size: var(--text-xs); font-weight: var(--weight-medium); }
	.net.off { background: #9a6a00; }
	.frame { margin: auto; width: min(70vw, 280px); aspect-ratio: 1; border: 3px solid rgb(255 255 255 / 0.9); border-radius: 24px; box-shadow: 0 0 0 100vmax rgb(0 0 0 / 0.35); }
	.aim { text-align: center; padding: var(--space-4); background: rgb(0 0 0 / 0.55); margin: 0; }
	.panel { margin: auto; padding: var(--space-6); background: var(--color-surface); color: var(--color-text); border-radius: var(--radius); max-width: 22rem; display: grid; gap: var(--space-3); }
	.verdict { position: fixed; inset: 0; border: 0; display: flex; flex-direction: column; align-items: center; justify-content: center; gap: var(--space-3); padding: var(--space-6); background: #c23b3b; color: #fff; text-align: center; font: inherit; }
	.verdict.ok { background: #1f8a5b; }
	.verdict strong { font-size: 2rem; }
	.verdict span { font-size: 1.125rem; }
	.icon { font-size: 5rem; line-height: 1; }
</style>
