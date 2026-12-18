<script lang="ts">
	import Icon from './Icon.svelte';
	import { floating } from './floating';
	import { pop } from './motion';
	// A dropdown drawn by the app, not the browser. It posts like a <select>
	// (a hidden input named `name`) and works with the keyboard:
	// arrows, Home/End, type-ahead, Enter/Space to pick, Esc to close.
	type Opt = { value: string; label: string };
	let { name, value = $bindable(''), options, id, placeholder = 'Pilih', required = false, label, onchange }: {
		name?: string; value?: string; options: (Opt | string)[]; id?: string; placeholder?: string; required?: boolean; label?: string; onchange?: (v: string) => void;
	} = $props();
	const opts = $derived(options.map((o) => (typeof o === 'string' ? { value: o, label: o } : o)));
	const current = $derived(opts.find((o) => o.value === value));
	let open = $state(false);
	let btn = $state<HTMLButtonElement>();
	let active = $state(0);
	let typed = '';
	let typedAt = 0;
	const lid = `lb-${Math.random().toString(36).slice(2, 8)}`;

	function show() {
		active = Math.max(0, opts.findIndex((o) => o.value === value));
		open = true;
	}
	function pick(i: number) {
		value = opts[i].value;
		open = false;
		onchange?.(value);
		btn?.focus();
	}
	function key(e: KeyboardEvent) {
		if (!open) {
			if (['ArrowDown', 'ArrowUp', 'Enter', ' '].includes(e.key)) { e.preventDefault(); show(); }
			return;
		}
		if (e.key === 'Escape') { e.preventDefault(); open = false; }
		else if (e.key === 'ArrowDown') { e.preventDefault(); active = Math.min(opts.length - 1, active + 1); }
		else if (e.key === 'ArrowUp') { e.preventDefault(); active = Math.max(0, active - 1); }
		else if (e.key === 'Home') { e.preventDefault(); active = 0; }
		else if (e.key === 'End') { e.preventDefault(); active = opts.length - 1; }
		else if (e.key === 'Enter' || e.key === ' ') { e.preventDefault(); pick(active); }
		else if (e.key === 'Tab') open = false;
		else if (e.key.length === 1) {
			typed = Date.now() - typedAt > 700 ? e.key.toLowerCase() : typed + e.key.toLowerCase();
			typedAt = Date.now();
			// start of the label first, then anywhere in it ("Kota Bandung" for "bandung")
			const i = opts.findIndex((o) => o.label.toLowerCase().startsWith(typed));
			if (i < 0) active = Math.max(0, opts.findIndex((o) => o.label.toLowerCase().includes(typed)));
			if (i >= 0) active = i;
		}
	}
	// keep the highlighted row in view
	$effect(() => { if (open) document.getElementById(`${lid}-${active}`)?.scrollIntoView({ block: 'nearest' }); });
</script>

{#if name}<input type="hidden" {name} {value} />{/if}
<button
	bind:this={btn} {id} type="button" class="sel" class:empty={!current} role="combobox" aria-haspopup="listbox" aria-expanded={open}
	aria-controls={lid} aria-label={label} aria-required={required || undefined}
	onclick={() => (open ? (open = false) : show())} onkeydown={key}
>
	<span>{current?.label ?? placeholder}</span><Icon name="chevron" size={18} />
</button>
{#if open && btn}
	<ul role="listbox" class="pop" id={lid} transition:pop use:floating={{ anchor: btn, close: () => (open = false) }}>
		{#each opts as o, i (o.value)}
			<!-- keyboard is handled on the combobox button -->
			<!-- svelte-ignore a11y_click_events_have_key_events -->
			<li
				id="{lid}-{i}" role="option" aria-selected={o.value === value} class:on={o.value === value} class:hot={i === active}
				onpointerenter={() => (active = i)} onpointerdown={(e) => { if (e.pointerType === 'mouse') { e.preventDefault(); pick(i); } }} onclick={() => pick(i)}
			>
				<span>{o.label}</span>{#if o.value === value}<Icon name="check" size={16} />{/if}
			</li>
		{/each}
	</ul>
{/if}

<style>
	.sel {
		display: flex; align-items: center; justify-content: space-between; gap: var(--space-2); width: 100%; min-height: var(--tap-min); padding: var(--space-2) var(--space-3);
		border: 1px solid var(--color-border); border-radius: var(--radius-sm); background: var(--color-surface); color: var(--color-text); font: inherit; text-align: left; cursor: pointer;
		transition: border-color var(--duration-fast), box-shadow var(--duration-base) var(--ease-out);
	}
	.sel span { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
	.sel.empty span { color: var(--color-text-muted); }
	.sel :global(svg) { flex: none; transition: rotate var(--duration-base) var(--ease-out); }
	.sel[aria-expanded='true'] :global(svg) { rotate: 180deg; }
	.sel:hover { border-color: var(--color-text); }
	.sel:focus-visible, .sel[aria-expanded='true'] { border-color: var(--color-focus); box-shadow: 0 0 0 4px color-mix(in srgb, var(--color-focus) 22%, transparent); outline: none; }
	.pop {
		position: fixed; z-index: 3000; margin: 0; padding: 6px; list-style: none; max-height: 320px; overflow: auto; touch-action: pan-y; -webkit-overflow-scrolling: touch; scrollbar-width: thin; border-radius: 16px;
		background: var(--color-surface); color: var(--color-text); border: 2px solid var(--color-text); box-shadow: 0 14px 0 -8px rgb(14 19 48 / 0.18), 0 20px 30px -12px rgb(14 19 48 / 0.35);
	}
	li { display: flex; align-items: center; justify-content: space-between; gap: var(--space-3); min-height: 44px; padding: 0 var(--space-3); border-radius: 10px; cursor: pointer; }
	li.hot { background: var(--color-primary-soft); color: var(--color-on-primary-soft); }
	li.on { font-weight: var(--weight-extrabold); }
</style>
