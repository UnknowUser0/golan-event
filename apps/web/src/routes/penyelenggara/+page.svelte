<script lang="ts">
	import { enhance } from '$app/forms';
	let { data, form } = $props();
	const roleName: Record<string, string> = { ROLE_OWNER: 'Pemilik', ROLE_STAFF_CHECKIN: 'Staf check-in', ROLE_FINANCE: 'Keuangan' };
</script>

<svelte:head><title>Penyelenggara — Golan Event</title></svelte:head>

<h1>Organisasi Anda</h1>
{#if data.orgs.length}
	<div class="grid">
		{#each data.orgs as o (o.id)}
			<a class="card org" href="/penyelenggara/{o.id}">
				<h2>{o.name}</h2>
				<span class="badge">{roleName[o.role ?? ''] ?? ''}</span>
			</a>
		{/each}
	</div>
{:else}
	<p class="muted">Anda belum tergabung di organisasi mana pun. Buat satu untuk mulai menjual tiket.</p>
{/if}

<section class="card new">
	<h2>Buat organisasi</h2>
	{#if form?.error}<p class="alert error" role="alert">{form.error}</p>{/if}
	<form method="POST" action="?/create" use:enhance>
		<div class="field"><label for="name">Nama</label><input id="name" name="name" required minlength="3" maxlength="80" value={form?.name ?? ''} /></div>
		<div class="field">
			<label for="slug">Alamat halaman</label>
			<input id="slug" name="slug" required data-filter="slug" maxlength="40" pattern="[a-z0-9][a-z0-9\-]{'{1,38}'}[a-z0-9]" value={form?.slug ?? ''} aria-describedby="slug-hint" />
			<p class="hint" id="slug-hint">Huruf kecil, angka dan tanda hubung, misal komunitas-jazz.</p>
		</div>
		<div class="field"><label for="description">Deskripsi singkat</label><textarea id="description" name="description" maxlength="2000">{form?.description ?? ''}</textarea></div>
		<button class="btn">Buat organisasi</button>
	</form>
</section>

<style>
	.org { color: inherit; text-decoration: none; }
	.new { margin-top: var(--space-8); max-width: 620px; }
</style>
