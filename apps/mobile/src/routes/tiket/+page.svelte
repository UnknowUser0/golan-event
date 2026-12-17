<script lang="ts">
	import { formatDate, formatTime } from '@golan/ui/format';
	import { friendly, offline } from '#lib/api.ts';
	import { logto } from '#lib/auth.ts';
	import { cached, refresh } from '#lib/tickets.ts';

	// The cache first: at a venue with no signal this is all there is.
	let c = $state(cached());
	let note = $state('');
	let signedIn = $state(true);

	const labels: Record<string, string> = {
		TICKET_STATUS_USED: 'Sudah dipakai',
		TICKET_STATUS_VOID: 'Tidak berlaku',
		TICKET_STATUS_TRANSFER_PENDING: 'Sedang dikirim'
	};

	(async () => {
		signedIn = await logto.isAuthenticated();
		if (!signedIn) return;
		try {
			c = await refresh();
			note = '';
		} catch (e) {
			note = offline(e) && c.savedAt
				? `Sedang offline. Ini tiket tersimpan per ${formatTime(new Date(c.savedAt).toISOString())}, QR-nya tetap bisa dipindai.`
				: friendly(e);
		}
	})();

	const upcoming = $derived(
		[...c.tickets].sort((a, b) => a.ticket.eventStartsAt.localeCompare(b.ticket.eventStartsAt))
	);
</script>

<h1>Tiket saya</h1>
{#if note}<p class="alert" role="status">{note}</p>{/if}

{#if !signedIn && !c.tickets.length}
	<div class="card stack">
		<p>Masuk dulu untuk melihat tiket Anda.</p>
		<a class="btn" href="/profil">Masuk</a>
	</div>
{:else if !c.tickets.length}
	<p class="card muted">Belum ada tiket. Cari acara seru di tab Jelajah.</p>
{:else}
	<ul class="stack list">
		{#each upcoming as h (h.ticket.id)}
			<li>
				<a class="card row ticket" href="/tiket/lihat?id={encodeURIComponent(h.ticket.id)}">
					<span class="grow">
						<strong>{h.ticket.eventTitle}</strong>
						<span class="muted">{formatDate(h.ticket.eventStartsAt)}, {formatTime(h.ticket.eventStartsAt)} · {h.ticket.tierName}</span>
					</span>
					{#if labels[h.ticket.status]}<span class="badge">{labels[h.ticket.status]}</span>{/if}
				</a>
			</li>
		{/each}
	</ul>
{/if}

<style>
	.list { list-style: none; padding: 0; }
	.ticket { color: inherit; text-decoration: none; min-height: var(--tap-min); }
	.grow { display: flex; flex-direction: column; flex: 1; gap: var(--space-1); }
</style>
