<script lang="ts" module>
	export type Pick = { id: string; name: string; slug: string; city: string; kyc?: string; logo: string; banner: string };
</script>

<script lang="ts">
	import { onMount } from 'svelte';
	import Icon from '@golan/ui/Icon.svelte';
	import { portal } from '@golan/ui/floating';
	// A modal that lists organizations as cards (banner, logo, name, city), so two organizations
	// with the same name can be told apart by how they look. Search is server side; "Muat lagi" pages on.
	let { onPick, onCancel, exclude = [] }: { onPick: (o: Pick) => void; onCancel: () => void; exclude?: string[] } = $props();
	let q = $state('');
	let orgs = $state<Pick[]>([]);
	let next = $state('');
	let loading = $state(false);
	let failed = $state(false);
	let input = $state<HTMLInputElement>();
	let timer: ReturnType<typeof setTimeout>;
	let seq = 0;

	async function load(more = false) {
		const mine = ++seq;
		loading = true;
		failed = false;
		try {
			const r = await fetch(`/admin/payout/organisasi?q=${encodeURIComponent(q)}${more && next ? `&page=${encodeURIComponent(next)}` : ''}`);
			if (!r.ok) throw new Error();
			const d: { orgs: Pick[]; next: string } = await r.json();
			if (mine !== seq) return; // a newer search is already running
			orgs = more ? [...orgs, ...d.orgs] : d.orgs;
			next = d.next;
		} catch {
			if (mine === seq) failed = true;
		} finally {
			if (mine === seq) loading = false;
		}
	}
	const search = () => { clearTimeout(timer); timer = setTimeout(() => load(), 250); };
	onMount(() => { load(); input?.focus(); return () => clearTimeout(timer); });
	const shown = $derived(orgs.filter((o) => !exclude.includes(o.id)));
</script>

<div class="golan-modal" role="presentation" use:portal onkeydown={(e) => e.key === 'Escape' && onCancel()} onpointerdown={(e) => e.target === e.currentTarget && onCancel()}>
	<div class="golan-modal-box box" role="dialog" aria-modal="true" aria-label="Pilih organisasi">
		<div class="top">
			<h2>Pilih organisasi</h2>
			<button type="button" class="x" aria-label="Tutup" onclick={onCancel}><Icon name="x" size={18} /></button>
		</div>
		<label class="sr-only" for="orgq">Cari nama, alamat halaman atau kota</label>
		<input id="orgq" bind:this={input} type="search" placeholder="Cari nama, alamat halaman atau kota" maxlength="80" bind:value={q} oninput={search} />
		<div class="grid" aria-busy={loading}>
			{#each shown as o (o.id)}
				<button type="button" class="org" onclick={() => onPick(o)}>
					<span class="ban" style:background-image={o.banner ? `url(${o.banner})` : undefined}></span>
					<span class="logo">{#if o.logo}<img src={o.logo} alt="" />{:else}<Icon name="building" size={22} />{/if}</span>
					<strong>{o.name}</strong>
					<small class="muted">/{o.slug}{o.city ? ` · ${o.city}` : ''}</small>
					{#if o.kyc === 'KYC_STATUS_APPROVED'}<span class="chip"><Icon name="shield" size={12} /> Terverifikasi</span>{/if}
				</button>
			{/each}
		</div>
		{#if failed}<p class="note" role="alert">Daftar organisasi gagal dimuat. <button type="button" class="lnk" onclick={() => load()}>Coba lagi</button></p>
		{:else if loading && !orgs.length}<p class="note">Memuat…</p>
		{:else if !shown.length}<p class="note">Tidak ada organisasi yang cocok.</p>{/if}
		{#if next && !failed}<div class="more"><button type="button" class="btn soft" disabled={loading} onclick={() => load(true)}>{loading ? 'Memuat…' : 'Muat lagi'}</button></div>{/if}
	</div>
</div>

<style>
	.box { width: min(46rem, 100%); max-height: min(90dvh, 44rem); overflow-y: auto; overscroll-behavior: contain; display: grid; gap: var(--space-3); align-content: start; padding: var(--space-4); }
	.top { display: flex; align-items: center; justify-content: space-between; gap: var(--space-3); }
	h2 { margin: 0; font-size: var(--text-lg); }
	.x { width: 40px; height: 40px; display: grid; place-items: center; border: 0; border-radius: 50%; background: var(--color-primary-soft); color: var(--color-on-primary-soft); cursor: pointer; }
	.grid { display: grid; grid-template-columns: repeat(auto-fill, minmax(13rem, 1fr)); gap: var(--space-3); }
	.org { position: relative; display: grid; gap: 2px; align-content: start; padding: 0 var(--space-3) var(--space-3); border: 2px solid var(--color-border); border-radius: 16px; background: var(--color-surface); color: inherit; font: inherit; text-align: left; cursor: pointer; overflow: hidden; transition: border-color var(--duration-fast), translate var(--duration-base) var(--ease-out); }
	.org:hover, .org:focus-visible { border-color: var(--color-text); translate: 0 -2px; outline: none; }
	.org:focus-visible { outline: 3px solid var(--color-focus); outline-offset: 2px; }
	.ban { height: 64px; margin: 0 calc(var(--space-3) * -1); background: var(--color-blue, #1538d6) center / cover; }
	.logo { width: 44px; height: 44px; margin-top: -22px; border-radius: 12px; display: grid; place-items: center; overflow: hidden; background: var(--color-surface); border: 3px solid var(--color-surface); box-shadow: 0 0 0 1px var(--color-border); color: var(--color-text-muted); }
	.logo img { width: 100%; height: 100%; object-fit: cover; }
	.org strong { margin-top: var(--space-1); overflow-wrap: anywhere; }
	.org small { overflow-wrap: anywhere; }
	.chip { justify-self: start; margin-top: var(--space-1); display: inline-flex; align-items: center; gap: 4px; padding: 2px 8px; border-radius: 999px; background: var(--color-ok-bg); color: var(--color-ok-text); font-size: var(--text-xs); font-weight: var(--weight-bold); }
	.note { margin: 0; color: var(--color-text-muted); font-size: var(--text-sm); font-weight: var(--weight-normal, 400); text-align: center; }
	.lnk { border: 0; background: none; color: var(--color-link); font: inherit; font-weight: var(--weight-bold); cursor: pointer; text-decoration: underline; }
	.more { display: grid; justify-items: center; }
</style>
