<script lang="ts">
	import Metric from '@golan/ui/Metric.svelte';
	import { enhance } from '$app/forms';
	import TicketCard from '#lib/components/TicketCard.svelte';
	import Pager from '@golan/ui/Pager.svelte';
	let { data, form } = $props();
	const upcoming = $derived(data.tickets.filter((t) => Date.parse(t.eventEndsAt) > Date.now() && t.status !== 'TICKET_STATUS_VOID'));
	const past = $derived(data.tickets.filter((t) => !upcoming.includes(t)));
	const ready = $derived(upcoming.filter((t) => t.status === 'TICKET_STATUS_VALID').length);
	const used = $derived(data.tickets.filter((t) => t.status === 'TICKET_STATUS_USED').length);
</script>

<svelte:head><title>Tiket saya · Golan Event</title></svelte:head>

<h1>Tiket saya</h1>

<div class="metrics m3">
	<Metric icon="ticket" label="Siap dipakai" value={ready} hint="Untuk acara yang akan datang" />
	<Metric icon="calendar" label="Acara mendatang" value={new Set(upcoming.map((t) => t.eventId)).size} hint="Dari semua tiket aktif" />
	<Metric icon="check" label="Sudah dipakai" value={used} hint="Tiket yang sudah dipindai" />
</div>

{#if data.incoming.length}
	<section class="sec">
		<h2>Tiket kiriman untukmu</h2>
		<div class="tickets">
			{#each data.incoming as t (t.id)}
				<TicketCard {t} from={t.holderName}>
					<form method="POST" action="?/accept" use:enhance>
						<input type="hidden" name="id" value={t.id} />
						<button class="btn">Terima tiket</button>
					</form>
				</TicketCard>
			{/each}
		</div>
	</section>
{/if}

<section class="sec">
	<h2>Acara mendatang</h2>
	<div class="tickets">
		{#each upcoming as t (t.id)}
			<TicketCard {t} href="/tiket/{t.id}" />
		{:else}
			<p class="muted">Belum ada tiket untuk acara mendatang. <a href="/cari">Cari acara</a>.</p>
		{/each}
	</div>
</section>

<section class="sec">
	<h2>Riwayat</h2>
	<div class="tickets">
		{#each past as t (t.id)}
			<TicketCard {t} past />
		{:else}
			<p class="muted">Tiket yang sudah lewat atau dipakai muncul di sini.</p>
		{/each}
	</div>
	<Pager next={data.next} nextHref={(t) => `?page=${encodeURIComponent(t)}`} firstHref={data.page ? '?' : undefined} label="Halaman tiket" />
</section>

<style>
	.sec { margin-top: var(--space-6); }
	h2 { font-size: var(--text-lg); margin: 0 0 var(--space-4); }
	/* Room for the offset shadow of each ticket. */
	.tickets { display: grid; grid-template-columns: repeat(auto-fill, minmax(min(100%, 25rem), 1fr)); gap: var(--space-5, 1.5rem) var(--space-6); padding: 0 6px 6px 0; }
	.tickets > p { grid-column: 1 / -1; margin: 0; }
</style>
