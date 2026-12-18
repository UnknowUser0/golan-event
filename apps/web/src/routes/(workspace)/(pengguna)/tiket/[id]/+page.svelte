<script lang="ts">
	import Disclosure from '@golan/ui/Disclosure.svelte';
	import { invalidateAll } from '$app/navigation';
	import { formatDate, formatTime } from '@golan/ui/format';
	import TicketQR from '@golan/ui/TicketQR.svelte';
	let { data, form } = $props();
	const t = $derived(data.t);
	// The offset fixes a phone with a wrong clock.
	const offsetMs = $derived(Date.parse(data.serverTime) - Date.now());

	// Coming back to the tab reloads, so a ticket that was used or sent
	// away meanwhile stops showing a code.
	$effect(() => {
		const onVisible = () => document.visibilityState === 'visible' && invalidateAll();
		document.addEventListener('visibilitychange', onVisible);
		return () => document.removeEventListener('visibilitychange', onVisible);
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

	{#if data.qrKey}
		<TicketQR ticketId={t.id} qrKey={data.qrKey} code={t.code} {offsetMs} initial={data.qr} />
		<Disclosure class="card" title="Kirim tiket ke teman">
			<form method="POST" action="?/transfer" class="stack">
				<div class="field">
					<label for="email">Email Google temanmu</label>
					<input id="email" name="email" type="email" required maxlength="254" autocomplete="email" value={form?.email ?? ''} />
					<p class="hint">Tiket pindah tangan setelah dia menerimanya. Kode lamamu langsung tidak berlaku.</p>
				</div>
				<button class="btn">Kirim tiket</button>
			</form>
		</Disclosure>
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
</style>
