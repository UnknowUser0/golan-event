<script lang="ts">
	import Icon from './Icon.svelte';
	// A whole-number field with its own − and + buttons (no browser spinner). Posts as text under `name`.
	// money: shows 1.500.000 while typing but posts plain digits; bare: no − and + buttons.
	let { name, value = $bindable(''), min = 0, max = 1_000_000_000, step = 1, id, required = false, label, readonly = false, money = false, bare = false, describedby }: {
		name?: string; value?: string; min?: number; max?: number; step?: number; id?: string; required?: boolean; label?: string; readonly?: boolean; money?: boolean; bare?: boolean; describedby?: string;
	} = $props();
	const group = (s: string) => s.replace(/\B(?=(\d{3})+(?!\d))/g, '.');
	const shown = $derived(money ? group(value) : value);
	const clamp = (n: number) => Math.min(max, Math.max(min, n));
	const bump = (d: number) => (value = String(clamp((Number(value) || 0) + d * step)));
	const clean = (e: Event & { currentTarget: HTMLInputElement }) => {
		const el = e.currentTarget;
		const digitsBefore = el.value.slice(0, el.selectionStart ?? el.value.length).replace(/\D/g, '').length;
		const t = el.value.replace(/\D/g, '').slice(0, String(max).length);
		value = t;
		el.value = money ? group(t) : t;
		if (money) {
			// keep the caret next to the same digit after the dots are re-inserted
			let seen = 0, pos = 0;
			while (pos < el.value.length && seen < digitsBefore) if (/\d/.test(el.value[pos++])) seen++;
			el.setSelectionRange(pos, pos);
		}
	};
</script>

<div class="num" class:bare>
	{#if money && name}<input type="hidden" {name} {value} />{/if}
	{#if !bare}<button type="button" aria-label="Kurangi" onclick={() => bump(-1)} disabled={readonly || Number(value) <= min}><Icon name="minus" size={18} /></button>{/if}
	<input {id} name={money ? undefined : name} {required} {readonly} type="text" inputmode="numeric" autocomplete="off" aria-label={label} aria-describedby={describedby} value={shown} oninput={clean} onblur={() => value !== '' && (value = String(clamp(Number(value))))} />
	{#if !bare}<button type="button" aria-label="Tambah" onclick={() => bump(1)} disabled={readonly || Number(value) >= max}><Icon name="plus" size={18} /></button>{/if}
</div>

<style>
	.num { display: flex; align-items: stretch; width: 100%; border: 1px solid var(--color-border); border-radius: var(--radius-sm); background: var(--color-surface); overflow: hidden; }
	.num:focus-within { border-color: var(--color-focus); box-shadow: 0 0 0 4px color-mix(in srgb, var(--color-focus) 22%, transparent); }
	input { border: 0 !important; border-radius: 0 !important; box-shadow: none !important; text-align: center; min-width: 0; font-variant-numeric: tabular-nums; }
	.bare input { text-align: left; }
	button { flex: none; width: 44px; display: grid; place-items: center; border: 0; background: var(--color-primary-soft); color: var(--color-on-primary-soft); cursor: pointer; transition: background var(--duration-fast), filter var(--duration-fast); }
	button:hover:not(:disabled) { filter: brightness(0.94); }
	button:disabled { opacity: 0.4; cursor: not-allowed; }
	button:focus-visible { outline: 3px solid var(--color-focus); outline-offset: -3px; }
</style>
