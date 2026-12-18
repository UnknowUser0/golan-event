<script lang="ts">
	import Icon from './Icon.svelte';
	import { portal } from './floating';
	import { pop as popIn } from './motion';
	import { fade } from 'svelte/transition';
	// A date and time picker drawn by the app. `value` is "YYYY-MM-DDTHH:mm" (what
	// <input type=datetime-local> posts), "YYYY-MM-DD" for mode=date, "HH:mm" for mode=time.
	let { name, value = $bindable(''), mode = 'datetime', id, required = false, label, placeholder }: {
		name?: string; value?: string; mode?: 'datetime' | 'date' | 'time'; id?: string; required?: boolean; label?: string; placeholder?: string;
	} = $props();
	const MONTHS = ['Januari', 'Februari', 'Maret', 'April', 'Mei', 'Juni', 'Juli', 'Agustus', 'September', 'Oktober', 'November', 'Desember'];
	const DAYS = ['Sen', 'Sel', 'Rab', 'Kam', 'Jum', 'Sab', 'Min'];
	const p2 = (n: number) => String(n).padStart(2, '0');
	const split = (v: string) => {
		const [d = '', t = ''] = mode === 'time' ? ['', v] : v.split('T');
		const [y, m, dd] = d.split('-').map(Number);
		const [h, mi] = t.split(':').map(Number);
		return { y: y || 0, m: m || 0, d: dd || 0, h: Number.isFinite(h) ? h : 0, mi: Number.isFinite(mi) ? mi : 0 };
	};
	const cur = $derived(split(value));
	const now = new Date();
	let open = $state(false);
	let btn = $state<HTMLButtonElement>();
	let vy = $state(now.getFullYear());
	let vm = $state(now.getMonth());
	// Tapping the month title jumps by month and year (a birth date is decades away).
	let jump = $state(false);
	const years = Array.from({ length: 111 }, (_, i) => now.getFullYear() + 10 - i);
	const text = $derived.by(() => {
		if (!value) return '';
		const date = cur.y ? `${cur.d} ${MONTHS[cur.m - 1].slice(0, 3)} ${cur.y}` : '';
		const time = `${p2(cur.h)}.${p2(cur.mi)}`;
		return mode === 'time' ? time : mode === 'date' ? date : `${date}, ${time}`;
	});
	// weeks start on Monday
	const cells = $derived.by(() => {
		const first = (new Date(vy, vm, 1).getDay() + 6) % 7;
		const n = new Date(vy, vm + 1, 0).getDate();
		return [...Array(first).fill(0), ...Array.from({ length: n }, (_, i) => i + 1)];
	});
	function set(over: Partial<ReturnType<typeof split>>) {
		const c = { ...cur, ...over };
		const t = `${p2(c.h)}:${p2(c.mi)}`;
		const d = `${c.y}-${p2(c.m)}-${p2(c.d)}`;
		value = mode === 'time' ? t : mode === 'date' ? d : `${d}T${t}`;
	}
	function show() {
		if (cur.y) { vy = cur.y; vm = cur.m - 1; }
		jump = false;
		open = true;
	}
	function go(delta: number) {
		const d = new Date(vy, vm + delta, 1);
		vy = d.getFullYear();
		vm = d.getMonth();
	}
	function today() {
		const t = new Date();
		vy = t.getFullYear(); vm = t.getMonth();
		set({ y: vy, m: vm + 1, d: t.getDate(), ...(value ? {} : { h: t.getHours(), mi: Math.round(t.getMinutes() / 5) * 5 % 60 }) });
	}
	const hours = Array.from({ length: 24 }, (_, i) => i);
	const mins = Array.from({ length: 12 }, (_, i) => i * 5);
	// bring the chosen hour/minute into view when the popup opens
	const focusMe = (n: HTMLElement) => n.focus({ preventScroll: true });
	function scrollSel(node: HTMLElement) { node.querySelectorAll('.on').forEach((e) => e.scrollIntoView({ block: 'center' })); }
</script>

{#if name}<input type="hidden" {name} {value} {required} />{/if}
<button bind:this={btn} {id} type="button" class="dt" class:empty={!value} aria-haspopup="dialog" aria-expanded={open} aria-label={label} onclick={() => (open ? (open = false) : show())} onkeydown={(e) => e.key === 'Escape' && (open = false)}>
	<span>{text || placeholder || (mode === 'time' ? 'Pilih jam' : 'Pilih tanggal')}</span><Icon name={mode === 'time' ? 'clock' : 'calendar'} size={18} />
</button>
{#if open && btn}
	<!-- one modal, one size, wherever the field sits -->
	<div class="scrim" use:portal transition:fade={{ duration: 160 }} onpointerdown={(e) => e.target === e.currentTarget && (open = false)} role="presentation">
	<div class="pop" transition:popIn role="dialog" aria-modal="true" tabindex="-1" aria-label="Pilih tanggal dan waktu" use:focusMe onkeydown={(e) => e.key === 'Escape' && ((open = false), btn?.focus())}>
		{#if mode !== 'time'}
			<div class="head">
				<button type="button" aria-label="Bulan sebelumnya" onclick={() => go(-1)}><Icon name="prev" size={18} /></button>
				<button type="button" class="ttl" aria-expanded={jump} aria-label="Pilih bulan dan tahun" onclick={() => (jump = !jump)}>{MONTHS[vm]} {vy}</button>
				<button type="button" aria-label="Bulan berikutnya" onclick={() => go(1)}><Icon name="next" size={18} /></button>
			</div>
			{#if jump}
				<div class="time jump" use:scrollSel>
					<div class="col" role="listbox" aria-label="Bulan">
						{#each MONTHS as mn, i}<button type="button" class:on={vm === i} onclick={() => (vm = i)}>{mn}</button>{/each}
					</div>
					<div class="col" role="listbox" aria-label="Tahun">
						{#each years as y}<button type="button" class:on={vy === y} onclick={() => (vy = y)}>{y}</button>{/each}
					</div>
				</div>
				<div class="foot"><span></span><button type="button" class="done" onclick={() => (jump = false)}>Pilih</button></div>
			{:else}
			<div class="grid" role="grid">
				{#each DAYS as d}<span class="dow">{d}</span>{/each}
				{#each cells as c}
					{#if c}
						<button type="button" class="day" class:on={cur.y === vy && cur.m === vm + 1 && cur.d === c} class:today={now.getFullYear() === vy && now.getMonth() === vm && now.getDate() === c} onclick={() => { set({ y: vy, m: vm + 1, d: c }); if (mode === 'date') { open = false; btn?.focus(); } }}>{c}</button>
					{:else}<span></span>{/if}
				{/each}
			</div>
			{/if}
		{/if}
		{#if mode !== 'date'}
			<div class="time" use:scrollSel>
				<div class="col" role="listbox" aria-label="Jam">
					{#each hours as h}<button type="button" class:on={value && cur.h === h} onclick={() => set({ h, ...(mode === 'time' || cur.y ? {} : {}) })}>{p2(h)}</button>{/each}
				</div>
				<span class="colon">:</span>
				<div class="col" role="listbox" aria-label="Menit">
					{#each mins as mi}<button type="button" class:on={value && cur.mi === mi} onclick={() => set({ mi })}>{p2(mi)}</button>{/each}
				</div>
			</div>
		{/if}
		<div class="foot" hidden={jump}>
			{#if mode !== 'time'}<button type="button" class="lnk" onclick={today}>Hari ini</button>{:else}<span></span>{/if}
			{#if !required && value}<button type="button" class="lnk" onclick={() => { value = ''; open = false; }}>Hapus</button>{/if}
			<button type="button" class="done" onclick={() => { open = false; btn?.focus(); }}>Selesai</button>
		</div>
	</div>
	</div>
{/if}

<style>
	.dt { display: flex; align-items: center; justify-content: space-between; gap: var(--space-2); width: 100%; min-height: var(--tap-min); padding: var(--space-2) var(--space-3); border: 1px solid var(--color-border); border-radius: var(--radius-sm); background: var(--color-surface); color: var(--color-text); font: inherit; text-align: left; cursor: pointer; transition: border-color var(--duration-fast), box-shadow var(--duration-base) var(--ease-out); }
	.dt.empty span { color: var(--color-text-muted); }
	.dt:hover { border-color: var(--color-text); }
	.dt:focus-visible, .dt[aria-expanded='true'] { border-color: var(--color-focus); box-shadow: 0 0 0 4px color-mix(in srgb, var(--color-focus) 22%, transparent); outline: none; }
	.scrim { position: fixed; inset: 0; z-index: 3000; display: grid; place-items: center; padding: var(--space-4); background: rgb(14 19 48 / 0.45); }
	.pop { width: min(340px, 100%); max-height: 100%; overflow-y: auto; overscroll-behavior: contain; padding: 12px; border-radius: 20px; background: var(--color-surface); color: var(--color-text); border: 2px solid var(--color-text); box-shadow: 0 14px 0 -8px rgb(14 19 48 / 0.18), 0 20px 30px -12px rgb(14 19 48 / 0.35); }
	.head { display: flex; align-items: center; justify-content: space-between; margin-bottom: 8px; }
	.head button { width: 44px; height: 44px; display: grid; place-items: center; border: 0; border-radius: 50%; background: var(--color-primary-soft); color: var(--color-on-primary-soft); cursor: pointer; }
	.head .ttl { width: auto; height: 44px; padding: 0 var(--space-3); border-radius: var(--radius-pill); background: transparent; color: inherit; font: inherit; font-weight: var(--weight-extrabold); }
	.head .ttl:hover { background: var(--color-primary-soft); }
	.jump { border-top: 0; margin-top: 0; padding-top: 0; }
	.jump .col { height: 220px; }
	.jump .col button { min-width: 96px; }
	.foot[hidden] { display: none; }
	.grid { display: grid; grid-template-columns: repeat(7, 1fr); gap: 2px; text-align: center; }
	.dow { font-size: var(--text-xs); color: var(--color-text-muted); font-weight: var(--weight-bold); padding-block: 4px; }
	.day { aspect-ratio: 1; min-height: 38px; border: 0; border-radius: 50%; background: transparent; color: inherit; font: inherit; cursor: pointer; transition: background var(--duration-fast), scale var(--duration-base) var(--ease-out); }
	.day:hover { background: var(--color-primary-soft); scale: 1.08; }
	.day.today { box-shadow: inset 0 0 0 2px var(--merah-muda); }
	.day.on { background: var(--kuning); color: var(--tinta); font-weight: var(--weight-extrabold); }
	.time { display: flex; align-items: center; justify-content: center; gap: 8px; margin-top: 10px; padding-top: 10px; border-top: 1.5px dashed var(--color-border); }
	.col { display: grid; gap: 2px; height: 132px; overflow-y: auto; padding: 2px 6px; scrollbar-width: thin; }
	.col button { min-height: 40px; min-width: 56px; border: 0; border-radius: 12px; background: transparent; color: inherit; font: inherit; font-variant-numeric: tabular-nums; cursor: pointer; }
	.col button:hover { background: var(--color-primary-soft); }
	.col button.on { background: var(--kuning); color: var(--tinta); font-weight: var(--weight-extrabold); }
	.colon { font-weight: var(--weight-extrabold); }
	.foot { display: flex; align-items: center; justify-content: space-between; gap: 8px; margin-top: 10px; }
	.lnk { min-height: 44px; padding: 0 8px; border: 0; background: none; color: var(--color-link); font: inherit; font-weight: var(--weight-bold); cursor: pointer; }
	.done { min-height: 44px; padding: 0 var(--space-4); border: 0; border-radius: var(--radius-pill); background: var(--color-primary); color: var(--color-on-primary); font: inherit; font-weight: var(--weight-extrabold); cursor: pointer; }
	button:focus-visible { outline: 3px solid var(--color-focus); outline-offset: 1px; }
</style>
