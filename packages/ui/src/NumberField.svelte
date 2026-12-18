<script lang="ts">
	import Icon from './Icon.svelte';
	// A whole-number field with its own − and + buttons (no browser spinner). Posts as text under `name`.
	let { name, value = $bindable(''), min = 0, max = 1_000_000_000, step = 1, id, required = false, label, readonly = false }: {
		name?: string; value?: string; min?: number; max?: number; step?: number; id?: string; required?: boolean; label?: string; readonly?: boolean;
	} = $props();
	const clamp = (n: number) => Math.min(max, Math.max(min, n));
	const bump = (d: number) => (value = String(clamp((Number(value) || 0) + d * step)));
	const clean = (e: Event & { currentTarget: HTMLInputElement }) => {
		const t = e.currentTarget.value.replace(/\D/g, '').slice(0, String(max).length);
		e.currentTarget.value = t;
		value = t;
	};
</script>

<div class="num">
	<button type="button" aria-label="Kurangi" onclick={() => bump(-1)} disabled={readonly || Number(value) <= min}><Icon name="minus" size={18} /></button>
	<input {id} {name} {required} {readonly} type="text" inputmode="numeric" autocomplete="off" aria-label={label} {value} oninput={clean} onblur={() => value !== '' && (value = String(clamp(Number(value))))} />
	<button type="button" aria-label="Tambah" onclick={() => bump(1)} disabled={readonly || Number(value) >= max}><Icon name="plus" size={18} /></button>
</div>

<style>
	.num { display: flex; align-items: stretch; width: 100%; border: 1px solid var(--color-border); border-radius: var(--radius-sm); background: var(--color-surface); overflow: hidden; }
	.num:focus-within { border-color: var(--color-focus); box-shadow: 0 0 0 4px color-mix(in srgb, var(--color-focus) 22%, transparent); }
	input { border: 0 !important; border-radius: 0 !important; box-shadow: none !important; text-align: center; min-width: 0; font-variant-numeric: tabular-nums; }
	button { flex: none; width: 44px; display: grid; place-items: center; border: 0; background: var(--color-primary-soft); color: var(--color-on-primary-soft); cursor: pointer; transition: background var(--duration-fast), filter var(--duration-fast); }
	button:hover:not(:disabled) { filter: brightness(0.94); }
	button:disabled { opacity: 0.4; cursor: not-allowed; }
	button:focus-visible { outline: 3px solid var(--color-focus); outline-offset: -3px; }
</style>
