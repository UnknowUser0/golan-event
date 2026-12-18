<script lang="ts">
	import { enhance } from '$app/forms';
	import Logo from '@golan/ui/Logo.svelte';
	let { data, form } = $props();
</script>

<svelte:head><title>Penyiapan awal — Golan Event</title><meta name="robots" content="noindex" /></svelte:head>

<main class="wrap">
	<a href="/" aria-label="Golan Event"><Logo size={36} /></a>
	<h1>Penyiapan awal</h1>
	<p class="muted">Platform ini belum punya super admin. Akun pertama yang lolos langkah ini memegang akses penuh, jadi lakukan dengan akun Google milik pengelola.</p>

	<ol class="steps">
		<li>Masuk dengan akun Google yang emailnya terverifikasi.</li>
		<li>Isi kode penyiapan. Kode ada di log <code>user-svc</code> (atau nilai <code>SETUP_CODE</code> di environment).</li>
	</ol>

	{#if !data.signedIn}
		<form method="POST" action="/masuk?kembali=/siapkan"><button class="btn primary">Masuk dengan Google</button></form>
	{:else}
		<p>Masuk sebagai <strong>{data.email}</strong>.</p>
		<form method="POST" use:enhance>
			{#if form?.error}<p class="alert error" role="alert">{form.error}</p>{/if}
			<label>
				<span>Kode penyiapan</span>
				<input name="setupCode" required maxlength="40" autocomplete="off" spellcheck="false" data-filter="code" />
			</label>
			<button class="btn primary">Jadikan saya super admin</button>
		</form>
	{/if}
</main>

<style>
	.wrap { max-width: 560px; margin: 0 auto; padding: var(--space-12) var(--space-4); display: grid; gap: var(--space-4); }
	form, label { display: grid; gap: var(--space-3); }
	.steps { padding-left: 1.25rem; display: grid; gap: var(--space-2); }
</style>
