<script lang="ts">
	import { afterNavigate } from '$app/navigation';
	import { page } from '$app/state';
	import Logo from '@golan/ui/Logo.svelte';
	import Icon from '@golan/ui/Icon.svelte';
	import ThemeToggle from '@golan/ui/ThemeToggle.svelte';
	import { floating } from '@golan/ui/floating';
	import { linksFor, workspaceAt, workspacesFor } from '#lib/workspaces.ts';
	let { data, children } = $props();
	let open = $state(false);
	let pop = $state<'' | 'space' | 'me'>('');
	let spaceBtn = $state<HTMLButtonElement>();
	let meBtn = $state<HTMLButtonElement>();
	afterNavigate(() => { open = false; pop = ''; });
	const path = $derived(page.url.pathname);
	const spaces = $derived(workspacesFor(data.me));
	const current = $derived(workspaceAt(path) ?? spaces[0]);

	// Inside one organization the sidebar shows that organization's menu.
	type OrgBase = { org: { id: string; name: string; kycStatus: string }; role?: string; logo?: string };
	const ob = $derived(page.data.orgBase as OrgBase | undefined);
	const orgBase = $derived(ob ? `/penyelenggara/${ob.org.id}` : '');
	const money = $derived(ob?.role === 'ROLE_OWNER' || ob?.role === 'ROLE_FINANCE');
	const orgLinks = $derived(
		ob
			? [
					{ href: orgBase, label: 'Ringkasan', icon: 'home', also: [`${orgBase}/acara`] },
					...(money ? [{ href: `${orgBase}/keuangan`, label: 'Keuangan', icon: 'wallet' }, { href: `${orgBase}/mutasi`, label: 'Mutasi', icon: 'list' }] : []),
					{ href: `${orgBase}/tim`, label: 'Tim', icon: 'users' },
					...(ob.role === 'ROLE_OWNER' ? [{ href: `${orgBase}/pengaturan`, label: 'Pengaturan', icon: 'settings' }] : [])
				]
			: []
	);
	const links = $derived<{ href: string; label: string; icon: string; also?: string[] }[]>(ob ? orgLinks : linksFor(current, data.me));
	// The longest matching link wins, so a section's home is not lit on its sub-pages.
	const active = $derived(
		[...links]
			.filter((l) => path === l.href || path.startsWith(l.href + '/') || l.also?.some((p) => path.startsWith(p)))
			.sort((a, b) => b.href.length - a.href.length)[0]?.href
	);
	// One shortcut per place: the thing you most likely came here to do.
	const approved = $derived(ob?.org.kycStatus === 'KYC_STATUS_APPROVED');
	const cta = $derived(
		ob && ob.role === 'ROLE_OWNER' && approved && path === orgBase ? { href: `${orgBase}/acara/baru`, label: 'Buat acara' }
		: current.id === 'pengguna' ? { href: '/cari', label: 'Cari acara' }
		: null
	);
	const roleName: Record<string, string> = { ROLE_OWNER: 'Pemilik', ROLE_STAFF_CHECKIN: 'Staf check-in', ROLE_FINANCE: 'Keuangan' };
	const kycName: Record<string, string> = { KYC_STATUS_APPROVED: 'Terverifikasi', KYC_STATUS_PENDING: 'Menunggu verifikasi', KYC_STATUS_REJECTED: 'Ditolak' };
	let search = $state<HTMLInputElement>();
	// "/" jumps to search, like most dashboards; typing in a field is left alone.
	function slash(e: KeyboardEvent) {
		const el = e.target as HTMLElement;
		if (e.key !== '/' || e.metaKey || e.ctrlKey || el.closest('input, textarea, select, [contenteditable]')) return;
		e.preventDefault();
		search?.focus();
	}
	const name = $derived(data.me?.name ?? data.me?.email ?? 'Akun saya');
	const initial = $derived(name.slice(0, 1).toUpperCase() || '?');
</script>

<svelte:window onkeydown={slash} />

<div class="shell">
	<aside id="ws-side" class:open>
		<a class="brand" href="/" aria-label="Golan Event, situs publik"><Logo size={34} /></a>

		{#if spaces.length > 1}
			<button type="button" class="switch" bind:this={spaceBtn} aria-haspopup="menu" aria-expanded={pop === 'space'} onclick={() => (pop = pop === 'space' ? '' : 'space')}>
				<span class="ic"><Icon name={current.icon} size={18} /></span>
				<span class="tx"><small>Ruang kerja</small><strong>{current.label}</strong></span>
				<Icon name="chevron" size={16} />
			</button>
		{/if}

		{#if ob}
			<a class="org" href={orgBase} title={ob.org.name}>
				<span class="lg">{#if ob.logo}<img src={ob.logo} alt="" width="40" height="40" />{:else}<Icon name="building" size={20} />{/if}</span>
				<span class="tx"><strong>{ob.org.name}</strong><small>{roleName[ob.role ?? ''] ?? 'Anggota'}{kycName[ob.org.kycStatus] ? ` · ${kycName[ob.org.kycStatus]}` : ''}</small></span>
			</a>
		{/if}

		<nav class="links" aria-label="Menu {ob ? ob.org.name : current.label}">
			{#each links as l (l.href)}
				<a href={l.href} aria-current={active === l.href ? 'page' : undefined}><Icon name={l.icon} size={18} /><span>{l.label}</span></a>
			{/each}
			{#if ob}<a class="sub" href="/penyelenggara"><Icon name="prev" size={16} /><span>Semua organisasi</span></a>{/if}
		</nav>

		<div class="foot">
			<button type="button" class="me" bind:this={meBtn} aria-haspopup="menu" aria-expanded={pop === 'me'} aria-label="Menu akun" onclick={() => (pop = pop === 'me' ? '' : 'me')}>
				{#if data.me?.picture}<img class="av" src={data.me.picture} alt="" width="38" height="38" />{:else}<span class="av ini">{initial}</span>{/if}
				<span class="tx"><strong>{name}</strong><small>{data.me?.email ?? ''}</small></span>
			</button>
			<ThemeToggle />
		</div>
	</aside>

	<div class="col">
		<header class="bar">
			<button type="button" class="burger" aria-expanded={open} aria-controls="ws-side" aria-label={open ? 'Tutup menu' : 'Buka menu'} onclick={() => (open = !open)}><Icon name={open ? 'x' : 'menu'} size={20} /></button>
			<form class="search" action="/cari" role="search">
				<Icon name="search" size={18} />
				<label class="sr-only" for="ws-q">Cari acara</label>
				<input id="ws-q" name="q" type="search" placeholder="Cari acara" maxlength="200" autocomplete="off" bind:this={search} />
				<kbd aria-hidden="true">/</kbd>
			</form>
			{#if cta}<a class="btn sm cta" href={cta.href}>{cta.label}</a>{/if}
		</header>
		<main id="isi">{@render children()}</main>
	</div>
</div>

{#if pop === 'space' && spaceBtn}
	<div class="pop" role="menu" use:floating={{ anchor: spaceBtn, close: () => (pop = '') }}>
		{#each spaces as w (w.id)}
			<a role="menuitem" href={w.home} class:cur={w.id === current.id}><Icon name={w.icon} size={18} />{w.label}</a>
		{/each}
	</div>
{/if}
{#if pop === 'me' && meBtn}
	<div class="pop" role="menu" use:floating={{ anchor: meBtn, close: () => (pop = '') }}>
		<a role="menuitem" href="/profil"><Icon name="user" size={18} />Profil</a>
		<a role="menuitem" href="/"><Icon name="home" size={18} />Situs publik</a>
		<form method="POST" action="/keluar"><button role="menuitem" type="submit"><Icon name="log-out" size={18} />Keluar</button></form>
	</div>
{/if}

<style>
	/* The sidebar is a sticker sheet floating on the page: hard shadow, same as the tickets. */
	.shell { display: grid; grid-template-columns: 324px minmax(0, 1fr); flex: 1 0 auto; min-height: 100dvh; }
	aside { position: sticky; top: var(--space-3); align-self: start; margin: var(--space-3) var(--space-4) var(--space-3) var(--space-3); height: calc(100dvh - var(--space-6)); display: flex; flex-direction: column; gap: var(--space-4); padding: var(--space-6) var(--space-4) var(--space-4); background: var(--color-surface); border: 2px solid var(--color-text); border-radius: 28px; box-shadow: 5px 5px 0 var(--color-text); overflow-y: auto; }
	.brand { color: var(--color-text); text-decoration: none; padding: 0 var(--space-2); }
	.tx { display: grid; grid-template-columns: minmax(0, 1fr); flex: 1; min-width: 0; text-align: left; }
	.tx strong { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
	small { color: var(--color-text-muted); font-size: var(--text-xs); overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
	.switch, .me { display: flex; align-items: center; gap: var(--space-3); width: 100%; min-height: 56px; padding: var(--space-2) var(--space-3); border-radius: 18px; border: 1.5px solid var(--color-border); background: var(--color-bg); color: var(--color-text); font: inherit; cursor: pointer; transition: border-color var(--duration-fast), background var(--duration-fast); }
	.switch > :global(svg) { margin-left: auto; flex: none; }
	.switch:hover, .me:hover, .switch[aria-expanded='true'], .me[aria-expanded='true'] { border-color: var(--color-text); }
	.ic { display: grid; place-items: center; width: 36px; height: 36px; border-radius: 12px; background: var(--kuning); color: var(--tinta); flex: none; }
	.org { display: flex; align-items: center; gap: var(--space-3); padding: var(--space-3); border-radius: 18px; background: var(--color-primary-soft); color: var(--color-on-primary-soft); text-decoration: none; }
	.lg { display: grid; place-items: center; width: 40px; height: 40px; border-radius: 14px; background: var(--kuning); color: var(--tinta); overflow: hidden; flex: none; }
	.lg img { width: 100%; height: 100%; object-fit: cover; }
	.links { display: grid; gap: var(--space-2); align-content: start; flex: 1; }
	.links a { display: flex; align-items: center; gap: var(--space-3); min-height: 46px; padding: 0 var(--space-3); border: 2px solid transparent; border-radius: 14px; color: var(--color-text); text-decoration: none; font-weight: var(--weight-bold); font-size: var(--text-sm); transition: background var(--duration-fast), translate var(--duration-base) var(--ease-out), box-shadow var(--duration-base) var(--ease-out); }
	.links a > span { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
	.links a:hover { background: var(--color-primary-soft); }
	.links a[aria-current='page'] { background: var(--kuning); color: var(--tinta); border-color: var(--color-text); box-shadow: 3px 3px 0 var(--color-text); translate: -1px -1px; }
	.links .sub { margin-top: var(--space-3); color: var(--color-text-muted); font-weight: var(--weight-medium); }
	.foot { display: flex; align-items: center; gap: var(--space-2); padding-top: var(--space-4); border-top: 1.5px dashed var(--color-border); }
	.me { min-height: 52px; border-color: transparent; background: transparent; padding: var(--space-1) var(--space-2); }
	.av { width: 38px; height: 38px; border-radius: 50%; object-fit: cover; flex: none; }
	.ini { display: grid; place-items: center; background: var(--merah-muda); color: var(--tinta); font-weight: var(--weight-extrabold); }
	.col { min-width: 0; display: flex; flex-direction: column; }
	/* Stays put while the page scrolls, so search is always one click away. */
	.bar { position: sticky; top: var(--space-3); z-index: 30; display: flex; align-items: center; gap: var(--space-3); margin: var(--space-3) var(--space-8) var(--space-4) 0; padding: var(--space-2) var(--space-3); background: var(--color-surface); border: 2px solid var(--color-text); border-radius: 28px; box-shadow: 5px 5px 0 var(--color-text); }
	.search { display: flex; align-items: center; gap: var(--space-2); flex: 1 1 auto; min-height: 48px; padding: 0 var(--space-3) 0 var(--space-4); border-radius: 999px; border: 1.5px solid var(--color-border); background: var(--color-bg); color: var(--color-text-muted); transition: border-color var(--duration-fast), box-shadow var(--duration-base); }
	.search:focus-within { border-color: var(--color-focus); box-shadow: 0 0 0 4px color-mix(in srgb, var(--color-focus) 22%, transparent); }
	.search input { flex: 1; min-width: 0; border: 0; outline: 0; background: transparent; color: var(--color-text); font: inherit; font-size: var(--text-sm); padding: 0; min-height: 0; box-shadow: none; }
	kbd { display: grid; place-items: center; width: 26px; height: 26px; border-radius: 8px; border: 1.5px solid var(--color-border); font: inherit; font-size: var(--text-xs); font-weight: var(--weight-bold); }
	.search:focus-within kbd { display: none; }
	.cta { margin-left: auto; }
	.pop { position: fixed; z-index: 3000; min-width: 240px; padding: 8px; border-radius: 18px; background: var(--color-surface); color: var(--color-text); border: 2px solid var(--color-text); box-shadow: 0 14px 0 -8px rgb(14 19 48 / 0.18), 0 20px 30px -12px rgb(14 19 48 / 0.35); display: grid; gap: 2px; animation: golan-pop-menu 0.16s var(--ease-out); }
	.pop a, .pop button { display: flex; align-items: center; gap: var(--space-3); width: 100%; min-height: 44px; padding: 0 12px; border: 0; border-radius: 12px; background: transparent; color: inherit; font: inherit; font-weight: var(--weight-bold); font-size: var(--text-sm); text-decoration: none; cursor: pointer; text-align: left; }
	.pop a:hover, .pop button:hover { background: var(--color-primary-soft); }
	.pop a.cur { background: var(--kuning); color: var(--tinta); }
	.pop form { margin: 0; }
	/* Every direct child of a page sits on one rhythm: no element touches the next. */
	main { container: ws / inline-size; display: grid; gap: var(--space-4); align-content: start; padding: var(--space-2) var(--space-8) var(--space-12) 0; width: 100%; flex: 1 0 auto; }
	main > :global(*) { margin: 0; min-width: 0; }
	main > :global(h1) { font-size: clamp(1.6rem, 1.2rem + 1vw, 2.1rem); }
	main > :global(h1 + p) { margin-top: calc(var(--space-2) * -1); }
	.burger { display: none; width: 48px; height: 48px; place-items: center; border-radius: 50%; border: 1.5px solid var(--color-border); background: var(--color-surface); color: var(--color-text); cursor: pointer; flex: none; }
	@media (max-width: 860px) {
		.shell { grid-template-columns: 1fr; }
		.burger { display: grid; }
		aside { display: none; position: fixed; inset: 92px 0 0 0; z-index: 29; margin: 0; height: auto; border: 0; border-radius: 0; box-shadow: none; overflow-y: auto; animation: golan-fade-up 0.25s var(--ease-out) both; }
		aside.open { display: flex; }
		aside .brand { display: none; }
		.bar { margin: var(--space-3); top: var(--space-3); }
		main { padding: var(--space-2) var(--space-4) var(--space-12); }
		.cta, kbd { display: none; }
		.search { max-width: none; }
	}
	@media (prefers-reduced-motion: reduce) { .links a { transition: none; } .links a[aria-current='page'] { translate: none; } }
</style>
