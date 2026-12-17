<script lang="ts">
	import { formatDate, formatTime } from '#lib/format.ts';
	let { data, form } = $props();
	const t = $derived(data.t);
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

	{#if data.qr}
		<div class="card pass">
			<div class="qr" role="img" aria-label="QR tiket {t.code}">{@html data.qr}</div>
			<p class="code">{t.code}</p>
			<p class="hint">Tunjukkan ke petugas di pintu masuk. Naikkan kecerahan layar supaya cepat terbaca.</p>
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
