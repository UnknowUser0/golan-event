<script lang="ts">
	import { page } from '$app/state';
	import { formatDate, formatTime } from '@golan/ui/format';
	import TicketQR from '@golan/ui/TicketQR.svelte';
	import { WEB_ORIGIN } from '#lib/config.ts';
	import { openUrl } from '@tauri-apps/plugin-opener';
	import { cached, refresh } from '#lib/tickets.ts';

	const id = page.url.searchParams.get('id') ?? '';
	let c = $state(cached());
	const h = $derived(c.tickets.find((x) => x.ticket.id === id));

	// Coming back to the app refreshes, so a ticket used or sent away
	// meanwhile stops showing a code. Offline it keeps the cached one.
	$effect(() => {
		const onVisible = () => document.visibilityState === 'visible' && refresh().then((r) => (c = r), () => {});
		document.addEventListener('visibilitychange', onVisible);
		return () => document.removeEventListener('visibilitychange', onVisible);
	});
</script>

{#if !h}
	<p class="card">Tiket tidak ditemukan di HP ini.</p>
	<a class="btn ghost" href="/tiket">Kembali ke tiket</a>
{:else}
	{@const t = h.ticket}
	<section class="stack">
		<header>
			<p class="muted">{formatDate(t.eventStartsAt)}, {formatTime(t.eventStartsAt)}</p>
			<h1>{t.eventTitle}</h1>
			<p>{t.tierName} · atas nama {t.holderName}</p>
		</header>
		{#if t.status === 'TICKET_STATUS_VALID' && h.qrKey}
			<TicketQR ticketId={t.id} qrKey={h.qrKey} code={t.code} offsetMs={c.offsetMs} />
			<!-- Transfers need the web's signed-in form; one place to keep it safe. -->
			<button class="btn ghost" onclick={() => openUrl(`${WEB_ORIGIN}/tiket/${encodeURIComponent(t.id)}`)}>Kirim tiket ke teman</button>
		{:else if t.status === 'TICKET_STATUS_TRANSFER_PENDING'}
			<p class="card">Tiket ini sedang dikirim ke <strong>{t.transferToEmail}</strong> dan menunggu diterima.</p>
		{:else if t.status === 'TICKET_STATUS_USED'}
			<p class="card">Tiket ini sudah dipakai masuk. Semoga acaranya seru!</p>
		{:else}
			<p class="card">Tiket ini tidak berlaku lagi.</p>
		{/if}
	</section>
{/if}
