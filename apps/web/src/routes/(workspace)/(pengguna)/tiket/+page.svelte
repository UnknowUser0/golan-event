<script lang="ts">
	import Metric from '@golan/ui/Metric.svelte';
	import Pager from '@golan/ui/Pager.svelte';
	import { formatDate, formatTime } from '@golan/ui/format';
	let { data, form } = $props();
	const upcoming = $derived(data.tickets.filter((t) => Date.parse(t.eventEndsAt) > Date.now() && t.status !== 'TICKET_STATUS_VOID'));
	const past = $derived(data.tickets.filter((t) => !upcoming.includes(t)));
	const ready = $derived(upcoming.filter((t) => t.status === 'TICKET_STATUS_VALID').length);
	const used = $derived(data.tickets.filter((t) => t.status === 'TICKET_STATUS_USED').length);
	const statusText: Record<string, string> = {
		TICKET_STATUS_VALID: 'Siap dipakai',
		TICKET_STATUS_USED: 'Sudah dipakai',
		TICKET_STATUS_VOID: 'Tidak berlaku',
		TICKET_STATUS_TRANSFER_PENDING: 'Sedang dikirim'
	};
</script>

<svelte:head><title>Tiket saya · Golan Event</title></svelte:head>

<h1>Tiket saya</h1>
{#if form?.error}<p class="alert error" role="alert">{form.error}</p>{/if}
{#if form?.ok}<p class="alert ok" role="status">{form.ok}</p>{/if}

<div class="metrics m3">
	<Metric icon="ticket" label="Siap dipakai" value={ready} hint="Untuk acara yang akan datang" />
	<Metric icon="calendar" label="Acara mendatang" value={new Set(upcoming.map((t) => t.eventId)).size} hint="Dari semua tiket aktif" />
	<Metric icon="check" label="Sudah dipakai" value={used} hint="Tiket yang sudah dipindai" />
</div>

{#if data.incoming.length}
	<section class="card">
		<h2>Tiket kiriman untukmu</h2>
		{#each data.incoming as t (t.id)}
			<form class="row item" method="POST" action="?/accept">
				<input type="hidden" name="id" value={t.id} />
				<div><strong>{t.eventTitle}</strong><p class="muted">{t.tierName} · dari {t.holderName}</p></div>
				<button class="btn">Terima</button>
			</form>
		{/each}
	</section>
{/if}

<div class="split">
	<section class="card">
		<h2>Acara mendatang</h2>
		{#each upcoming as t (t.id)}
			<a class="row item" href="/tiket/{t.id}">
				<div>
					<strong>{t.eventTitle}</strong>
					<p class="muted">{t.tierName} · {formatDate(t.eventStartsAt)}, {formatTime(t.eventStartsAt)}</p>
				</div>
				<span class="badge {t.status === 'TICKET_STATUS_VALID' ? 'good' : ''}">{statusText[t.status]}</span>
			</a>
		{:else}
			<p class="muted">Belum ada tiket untuk acara mendatang. <a href="/cari">Cari acara</a>.</p>
		{/each}
	</section>
	<section class="card">
		<h2>Riwayat</h2>
		{#each past as t (t.id)}
			<div class="item"><div><strong>{t.eventTitle}</strong><p class="muted">{t.tierName} · {statusText[t.status]}</p></div></div>
		{:else}
			<p class="muted">Tiket yang sudah lewat atau dipakai muncul di sini.</p>
		{/each}
		<Pager next={data.next} nextHref={(t) => `?page=${encodeURIComponent(t)}`} firstHref={data.page ? '?' : undefined} label="Halaman tiket" />
	</section>
</div>

<style>
	h2 { font-size: var(--text-lg); margin: 0 0 var(--space-2); }
	.item { justify-content: space-between; text-decoration: none; color: inherit; padding-block: var(--space-3); border-top: 1px solid var(--color-border); }
	.item:hover strong { text-decoration: underline; }
	.item p { margin: 0; }
</style>
