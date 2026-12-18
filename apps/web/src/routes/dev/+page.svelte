<script lang="ts">
	import Icon from '@golan/ui/Icon.svelte';
	let { data } = $props();
	const roles = [
		{ id: 'tamu', label: 'Tamu', hint: 'belum masuk' },
		{ id: 'pengguna', label: 'Pengguna', hint: 'Dewi Lestari' },
		{ id: 'penyelenggara', label: 'Penyelenggara', hint: 'Raka Mahendra' },
		{ id: 'baru', label: 'Akun baru', hint: 'belum onboarding' },
		{ id: 'admin', label: 'Super admin', hint: 'Admin Golan' }
	];
	const groups = $derived([...new Set(data.pages.map((p) => p.group))]);
</script>

<svelte:head><title>Mode dev · Golan Event</title><meta name="robots" content="noindex" /></svelte:head>

<section class="dev">
	<h1 class="display">Mode dev</h1>
	<p class="lede">Semua data di sini contoh. Tidak ada backend, Logto, atau pembayaran yang terhubung. Ubah file, halaman langsung ikut berubah.</p>

	<form method="POST" action="?/role" class="roles" aria-label="Masuk sebagai">
		{#each roles as r (r.id)}
			<button name="role" value={r.id} class="role" aria-pressed={data.role === r.id}>
				<strong>{r.label}</strong><small>{r.hint}</small>
			</button>
		{/each}
	</form>

	{#each groups as g (g)}
		<h2>{g}</h2>
		<ul class="pages">
			{#each data.pages.filter((p) => p.group === g) as p (p.href)}
				<li>
					<a href={p.href}><span>{p.label}</span><code>{p.href}</code></a>
					{#if p.needs && p.needs !== data.role && !(p.needs === 'pengguna' && data.role === 'admin')}
						<small class="warn"><Icon name="lock" size={14} />butuh peran {p.needs}</small>
					{/if}
				</li>
			{/each}
		</ul>
	{/each}
</section>

<style>
	.dev { padding-block: var(--space-8); max-width: 60rem; }
	.lede { color: var(--color-text-muted); margin-block: var(--space-3) var(--space-6); max-width: 60ch; }
	h2 { margin-top: var(--space-8); font-size: var(--text-lg, 1.25rem); }
	.roles { display: flex; flex-wrap: wrap; gap: var(--space-3); }
	.role {
		display: grid; text-align: left; gap: 2px; padding: var(--space-3) var(--space-4); min-height: 44px; border-radius: var(--radius-md, 14px);
		border: 2px solid var(--color-ink, #0e1330); background: var(--color-surface); color: var(--color-text); cursor: pointer; font: inherit;
		transition: translate 0.2s var(--ease-out), background 0.2s;
	}
	.role:hover { translate: 0 -2px; }
	.role[aria-pressed='true'] { background: var(--color-sun, #f5b700); color: #0e1330; }
	.role small { opacity: 0.75; }
	.pages { list-style: none; padding: 0; margin: var(--space-3) 0 0; display: grid; gap: var(--space-2); grid-template-columns: repeat(auto-fill, minmax(18rem, 1fr)); }
	.pages li { display: grid; gap: 2px; }
	.pages a {
		display: flex; justify-content: space-between; gap: var(--space-3); align-items: baseline; padding: var(--space-3) var(--space-4); min-height: 44px;
		border: 1px solid var(--color-border); border-radius: var(--radius-md, 14px); background: var(--color-surface); color: inherit; text-decoration: none;
		transition: translate 0.2s var(--ease-out), border-color 0.2s;
	}
	.pages a:hover { translate: 0 -2px; border-color: var(--color-text); }
	code { font-size: 0.75rem; color: var(--color-text-muted); overflow-wrap: anywhere; }
	.warn { display: inline-flex; gap: 4px; align-items: center; color: var(--color-text-muted); padding-inline: var(--space-2); }
</style>
