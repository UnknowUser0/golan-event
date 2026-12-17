<script lang="ts">
	import { page } from '$app/state';
	import { openUrl } from '@tauri-apps/plugin-opener';
	import { formatDate, formatPrice, formatTime } from '@golan/ui/format';
	import type { GolanEvent } from '@golan/ui/types';
	import { api, friendly } from '#lib/api.ts';
	import { WEB_ORIGIN } from '#lib/config.ts';
	import { covers } from '#lib/media.ts';
	import { active, remind, unremind } from '#lib/reminder.ts';
	import { cached } from '#lib/tickets.ts';

	const slug = page.url.searchParams.get('slug') ?? '';
	let ev = $state<GolanEvent | null>(null);
	let cover = $state('');
	let error = $state('');
	let note = $state('');
	let reminded = $state(false);

	// The next time a tier goes on sale: what a war reminder rings for.
	const opensAt = $derived(
		ev?.tiers
			.map((t) => t.saleStartsAt)
			.filter((s): s is string => !!s && Date.parse(s) > Date.now())
			.sort()[0] ?? ''
	);

	(async () => {
		try {
			ev = (await api<{ event: GolanEvent }>(`/api/public/v1/events/${encodeURIComponent(slug)}`, { anonymous: true })).event;
			reminded = !!active(ev.id);
			cover = (await covers([ev.coverMediaId]))[ev.coverMediaId] ?? '';
		} catch (e) {
			error = friendly(e);
		}
	})();

	async function toggle() {
		if (!ev) return;
		note = '';
		if (reminded) {
			await unremind(ev.id);
			reminded = false;
			return;
		}
		// The ticket cache knows the server clock if anything does.
		const r = await remind(ev, opensAt, cached().offsetMs);
		if (r === 'set') {
			reminded = true;
			note = `Kami ingatkan 10 menit sebelum ${formatTime(opensAt, ev.timezone)}.`;
		} else if (r === 'denied') {
			note = 'Izinkan notifikasi untuk Golan di pengaturan HP Anda.';
		} else {
			note = 'Penjualan sebentar lagi dibuka, langsung saja masuk antrean.';
		}
	}

	// Checkout (QRIS, waiting room, Turnstile) runs on the web: one place to
	// keep war-proof. The app opens it in the browser.
	const buy = () => ev && openUrl(`${WEB_ORIGIN}/acara/${encodeURIComponent(ev.slug)}`);
</script>

{#if error}
	<p class="alert error" role="alert">{error}</p>
	<a class="btn ghost" href="/">Kembali</a>
{:else if !ev}
	<div class="card skeleton" aria-busy="true"></div>
{:else}
	<article class="stack">
		{#if cover}<img src={cover} alt="" class="cover" />{/if}
		<header>
			<p class="muted">{formatDate(ev.startsAt, ev.timezone)}, {formatTime(ev.startsAt, ev.timezone)} · {ev.venue?.city || 'Online'}</p>
			<h1>{ev.title}</h1>
			{#if ev.summary}<p>{ev.summary}</p>{/if}
		</header>
		<section class="card stack">
			<h2>Tiket</h2>
			{#each ev.tiers as t (t.id)}
				<div class="row tier">
					<span>{t.name}</span>
					<strong>{t.price?.idr && t.price.idr !== '0' ? formatPrice(t.price.idr) : 'Gratis'}</strong>
				</div>
				{#if t.saleStartsAt && Date.parse(t.saleStartsAt) > Date.now()}
					<p class="hint">Dibuka {formatDate(t.saleStartsAt, ev.timezone)}, {formatTime(t.saleStartsAt, ev.timezone)}</p>
				{/if}
			{/each}
			<button class="btn" onclick={buy}>Beli tiket</button>
			<p class="hint">Pembayaran QRIS dan ruang antrean dibuka di browser. Tiketnya muncul di tab Tiket.</p>
			{#if opensAt}
				<button class="btn soft" onclick={toggle} aria-pressed={reminded}>
					{reminded ? 'Pengingat aktif · batalkan' : 'Ingatkan saya saat dibuka'}
				</button>
			{/if}
			{#if note}<p class="alert ok" role="status">{note}</p>{/if}
		</section>
		{#if ev.venue?.name}
			<section class="card"><h2>Lokasi</h2><p>{ev.venue.name}<br /><span class="muted">{ev.venue.address}</span></p></section>
		{/if}
		{#if ev.description}<section class="card desc"><h2>Tentang acara</h2><p>{ev.description}</p></section>{/if}
	</article>
{/if}

<style>
	.cover { border-radius: var(--radius); aspect-ratio: 16 / 9; object-fit: cover; width: 100%; }
	.tier { justify-content: space-between; }
	.desc p { white-space: pre-line; }
	.skeleton { height: 320px; background: var(--color-primary-soft); }
</style>
