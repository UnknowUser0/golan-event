<script lang="ts">
	import Disclosure from '@golan/ui/Disclosure.svelte';
	import { formatDate, formatTime } from '@golan/ui/format';
	let { data, form } = $props();
	const upcoming = $derived(data.tickets.filter((t) => Date.parse(t.eventEndsAt) > Date.now() && t.status !== 'TICKET_STATUS_VOID'));
	const past = $derived(data.tickets.filter((t) => !upcoming.includes(t)));
	const statusText: Record<string, string> = {
		TICKET_STATUS_VALID: 'Siap dipakai',
		TICKET_STATUS_USED: 'Sudah dipakai',
		TICKET_STATUS_VOID: 'Tidak berlaku',
		TICKET_STATUS_TRANSFER_PENDING: 'Sedang dikirim'
	};
</script>

<svelte:head><title>Tiket saya · Golan Event</title></svelte:head>

<section class="stack">
	<h1>Tiket saya</h1>
	{#if form?.error}<p class="alert error" role="alert">{form.error}</p>{/if}
	{#if form?.ok}<p class="alert ok" role="status">{form.ok}</p>{/if}

	{#if data.incoming.length}
		<div class="card stack">
			<h2>Tiket kiriman untukmu</h2>
			{#each data.incoming as t (t.id)}
				<form class="row item" method="POST" action="?/accept">
					<input type="hidden" name="id" value={t.id} />
					<div><strong>{t.eventTitle}</strong><p class="muted">{t.tierName} · dari {t.holderName}</p></div>
					<button class="btn">Terima</button>
				</form>
			{/each}
		</div>
	{/if}

	{#each upcoming as t (t.id)}
		<a class="card row item" href="/tiket/{t.id}">
			<div>
				<strong>{t.eventTitle}</strong>
				<p class="muted">{t.tierName} · {formatDate(t.eventStartsAt)}, {formatTime(t.eventStartsAt)}</p>
			</div>
			<span class="badge {t.status === 'TICKET_STATUS_VALID' ? 'good' : ''}">{statusText[t.status]}</span>
		</a>
	{:else}
		<p class="muted">Belum ada tiket untuk acara mendatang. <a href="/">Cari acara</a>.</p>
	{/each}

	{#if past.length}
		<Disclosure title={`Riwayat (${past.length})`}>
			{#each past as t (t.id)}
				<p class="muted">{t.eventTitle} · {t.tierName} · {statusText[t.status]}</p>
			{/each}
		</Disclosure>
	{/if}
</section>

<style>
	.item { justify-content: space-between; text-decoration: none; color: inherit; }
	.item p { margin: 0; }
</style>
