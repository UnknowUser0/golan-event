<script lang="ts">
	import { page } from '$app/state';
	let { children } = $props();
	const links = [
		['/admin', 'Verifikasi & pengguna'],
		['/admin/payout', 'Pencairan'],
		['/admin/biaya-platform', 'Biaya platform'],
		['/admin/moderasi', 'Moderasi'],
		['/admin/audit', 'Log audit']
	] as const;
</script>

<nav class="row subnav" aria-label="Admin">
	{#each links as [href, label] (href)}
		<a {href} aria-current={page.url.pathname === href ? 'page' : undefined}>{label}</a>
	{/each}
</nav>
{@render children()}

<style>
	.subnav { gap: var(--space-3); margin-bottom: var(--space-4); flex-wrap: wrap; }
	.subnav a { padding: var(--space-1) var(--space-2); border-radius: var(--radius); color: var(--color-text-muted); text-decoration: none; }
	.subnav a[aria-current='page'] { background: var(--color-primary-soft); color: var(--color-on-primary-soft); font-weight: 600; }
</style>
