<script lang="ts">
	import Icon from '@golan/ui/Icon.svelte';
	import { formatDate, formatTime } from '@golan/ui/format';
	import type { Snippet } from 'svelte';
	import type { Ticket } from '@golan/ui/types';
	// A ticket you can hold: the body on the left, a stub on the right behind a perforation, with
	// a notch cut into the edge above and below it. A link when it leads to the QR code.
	let { t, href, past = false, from = '', children }: { t: Ticket; href?: string; past?: boolean; from?: string; children?: Snippet } = $props();
	const status: Record<string, { text: string; tone: string }> = {
		TICKET_STATUS_VALID: { text: 'Siap dipakai', tone: 'valid' },
		TICKET_STATUS_USED: { text: 'Sudah dipakai', tone: 'used' },
		TICKET_STATUS_VOID: { text: 'Tidak berlaku', tone: 'void' },
		TICKET_STATUS_TRANSFER_PENDING: { text: 'Sedang dikirim', tone: 'sent' }
	};
	const s = $derived(status[t.status] ?? { text: '', tone: 'used' });
</script>

<div class="tkw" class:past>
	<svelte:element this={href ? 'a' : 'div'} class="tk {s.tone}" {href} aria-label={href ? `Buka tiket ${t.eventTitle}` : undefined}>
		<div class="main">
			<span class="tier">{t.tierName}</span>
			<h2 class="display">{t.eventTitle}</h2>
			<p class="meta"><Icon name="calendar" size={15} /> {formatDate(t.eventStartsAt)}</p>
			<p class="meta"><Icon name="clock" size={15} /> {formatTime(t.eventStartsAt)}{from ? ` · dari ${from}` : t.holderName ? ` · ${t.holderName}` : ''}</p>
		</div>
		<div class="stub">
			<span class="code" aria-hidden="true"></span>
			<span class="st">{s.text}</span>
			{#if href}<span class="go" aria-hidden="true"><Icon name="next" size={18} /></span>{/if}
		</div>
	</svelte:element>
	{#if children}<div class="act">{@render children()}</div>{/if}
</div>

<style>
	.tkw { --stub: 7.5rem; --r: 13px; display: grid; gap: var(--space-2); min-width: 0; }
	/* The outline is drop-shadows of the cut-out shape, so it follows the notches; the last one is the offset shadow. */
	.tk {
		--bg: var(--color-surface); --accent: var(--kuning);
		position: relative; display: grid; grid-template-columns: minmax(0, 1fr) var(--stub); color: inherit; text-decoration: none;
		background: var(--bg); border-radius: 18px;
		-webkit-mask: radial-gradient(circle var(--r) at calc(100% - var(--stub)) 0, #0000 98%, #000) top / 100% 51% no-repeat, radial-gradient(circle var(--r) at calc(100% - var(--stub)) 100%, #0000 98%, #000) bottom / 100% 51% no-repeat;
		mask: radial-gradient(circle var(--r) at calc(100% - var(--stub)) 0, #0000 98%, #000) top / 100% 51% no-repeat, radial-gradient(circle var(--r) at calc(100% - var(--stub)) 100%, #0000 98%, #000) bottom / 100% 51% no-repeat;
		transition: translate var(--duration-base) var(--ease-out);
	}
	.tkw { filter: drop-shadow(2px 0 0 var(--color-text)) drop-shadow(-2px 0 0 var(--color-text)) drop-shadow(0 2px 0 var(--color-text)) drop-shadow(0 -2px 0 var(--color-text)) drop-shadow(5px 6px 0 var(--color-text)); }
	a.tk:hover, a.tk:focus-visible { translate: -2px -3px; outline: none; }
	a.tk:focus-visible .go { outline: 3px solid var(--color-focus); }
	.main { padding: var(--space-4) var(--space-4) var(--space-4) var(--space-5, 1.5rem); display: grid; gap: 2px; align-content: center; min-width: 0; }
	.tier { justify-self: start; padding: 2px 10px; border-radius: 999px; background: var(--accent); color: var(--tinta); font-size: var(--text-xs); font-weight: var(--weight-extrabold); margin-bottom: var(--space-1); }
	h2 { margin: 0 0 var(--space-1); font-size: 1.25rem; line-height: 1.15; display: -webkit-box; -webkit-line-clamp: 2; line-clamp: 2; -webkit-box-orient: vertical; overflow: hidden; overflow-wrap: anywhere; }
	.meta { margin: 0; display: flex; align-items: center; gap: var(--space-2); font-size: var(--text-sm); color: var(--color-text-muted); min-width: 0; }
	.stub {
		position: relative; display: grid; justify-items: center; align-content: center; gap: var(--space-2); padding: var(--space-3);
		background: var(--accent); color: var(--tinta); text-align: center;
		/* the perforation */
		border-left: 3px dashed var(--color-text);
	}
	.code { width: 100%; height: 34px; border-radius: 3px; background: repeating-linear-gradient(90deg, var(--tinta) 0 2px, transparent 2px 4px, var(--tinta) 4px 5px, transparent 5px 8px, var(--tinta) 8px 11px, transparent 11px 13px); opacity: 0.85; }
	.st { font-size: var(--text-xs); font-weight: var(--weight-extrabold); line-height: 1.2; }
	.go { width: 30px; height: 30px; display: grid; place-items: center; border-radius: 50%; background: var(--tinta); color: #fff; }
	.used, .void { --accent: var(--color-border); }
	.void .main { opacity: 0.6; }
	.void h2 { text-decoration: line-through; }
	.sent { --accent: var(--merah-muda); }
	.past .tk { --bg: var(--color-bg); }
	.past { opacity: 0.8; filter: grayscale(0.4) drop-shadow(2px 0 0 var(--color-text)) drop-shadow(-2px 0 0 var(--color-text)) drop-shadow(0 2px 0 var(--color-text)) drop-shadow(0 -2px 0 var(--color-text)); }
	.act { display: flex; gap: var(--space-2); justify-content: flex-end; padding-top: var(--space-1); }
	@media (max-width: 420px) { .tkw { --stub: 6rem; } .main { padding-left: var(--space-4); } }
	@media (prefers-reduced-motion: reduce) { .tk { transition: none; } }
</style>
