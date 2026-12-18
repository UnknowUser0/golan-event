<script lang="ts">
	import { flip } from 'svelte/animate';
	import Icon from './Icon.svelte';
	import { toasts, dismiss, type Toast } from './toast.svelte';
	import { pop } from './motion';

	const icon = { ok: 'check', error: 'alert', warn: 'info' } as const;
	const still = () => typeof matchMedia === 'function' && matchMedia('(prefers-reduced-motion: reduce)').matches;

	// Closes itself after a while; hovering or focusing a toast holds it so it can be read.
	function life(node: HTMLElement, t: Toast) {
		let left = t.kind === 'error' ? 8000 : 5000;
		let started = 0;
		let timer: ReturnType<typeof setTimeout>;
		const run = () => { started = Date.now(); timer = setTimeout(() => dismiss(t.id), left); };
		const hold = () => { clearTimeout(timer); left -= Date.now() - started; };
		const resume = () => { if (!node.matches(':hover, :focus-within')) run(); };
		node.addEventListener('pointerenter', hold);
		node.addEventListener('pointerleave', resume);
		node.addEventListener('focusin', hold);
		node.addEventListener('focusout', resume);
		run();
		return { destroy: () => clearTimeout(timer) };
	}
</script>

<div class="toasts" role="region" aria-label="Pemberitahuan">
	{#each toasts as t (t.id)}
		<div class="toast {t.kind}" role={t.kind === 'ok' ? 'status' : 'alert'} use:life={t}
			in:pop={{ y: -12 }} out:pop={{ y: -8, duration: 200 }} animate:flip={{ duration: still() ? 0 : 250 }}>
			<Icon name={icon[t.kind]} size={20} />
			<p>{t.text}</p>
			<button type="button" class="x" aria-label="Tutup pemberitahuan" onclick={() => dismiss(t.id)}><Icon name="x" size={16} /></button>
		</div>
	{/each}
</div>

<style>
	/* top right, over the header: toasts are short-lived, so covering it briefly is fine */
	.toasts { position: fixed; z-index: 70; right: var(--space-6); top: var(--space-4); width: min(28rem, calc(100vw - var(--space-6))); display: grid; gap: var(--space-2); pointer-events: none; }
	.toast { pointer-events: auto; display: flex; align-items: flex-start; gap: var(--space-3); padding: var(--space-3) var(--space-2) var(--space-3) var(--space-4); border-radius: 18px; border: 2px solid var(--color-text); box-shadow: 4px 4px 0 var(--color-text); transform-origin: top right; }
	.toast p { margin: 0; flex: 1; min-width: 0; font-weight: var(--weight-bold); font-size: var(--text-sm); overflow-wrap: anywhere; padding-top: 1px; }
	.toast :global(.ico) { margin-top: 1px; }
	.ok { background: var(--color-ok-bg); color: var(--color-ok-text); }
	.error { background: var(--color-urgent-bg); color: var(--color-urgent-text); }
	.warn { background: var(--color-primary-soft); color: var(--color-on-primary-soft); }
	.x { flex: none; width: 32px; height: 32px; display: grid; place-items: center; border: 0; border-radius: 50%; background: transparent; color: inherit; cursor: pointer; }
	.x:hover { background: rgb(0 0 0 / 0.1); }
	.x:focus-visible { outline: 3px solid var(--color-focus); outline-offset: 1px; }
	@media (max-width: 860px) { .toasts { right: var(--space-3); top: var(--space-3); } }
</style>
