<script lang="ts">
	import { enhance } from '$app/forms';
	import Logo from '@golan/ui/Logo.svelte';
	import DateTime from '@golan/ui/DateTime.svelte';
	import Select from '@golan/ui/Select.svelte';
	import PlacePicker from '#lib/components/PlacePicker.svelte';
	let { data, form } = $props();
	/* svelte-ignore state_referenced_locally */
	let birthDate = $state(form?.birthDate ?? '');
	/* svelte-ignore state_referenced_locally */
	let gender = $state(form?.gender ?? '');
	/* svelte-ignore state_referenced_locally */
	let country = $state(form?.country ?? '');
	/* svelte-ignore state_referenced_locally */
	let city = $state(form?.city ?? '');
	const genders = [{ value: 'male', label: 'Laki-laki' }, { value: 'female', label: 'Perempuan' }, { value: 'undisclosed', label: 'Tidak ingin menyebutkan' }];
</script>

<svelte:head><title>Selamat datang — Golan Event</title></svelte:head>

<main class="wrap">
	<a href="/" aria-label="Golan Event"><Logo size={36} /></a>
	<h1>Kenalan dulu</h1>
	<p class="muted">Data ini melengkapi akun Anda. Mau menjual tiket? Buat organisasi setelah ini, di menu Penyelenggara.</p>

	<form method="POST" use:enhance>
		{#if form?.error}<p class="alert error" role="alert">{form.error}</p>{/if}
		<div class="field">
			<label for="displayName">Nama</label>
			<input id="displayName" name="displayName" required minlength="2" maxlength="60" value={form?.displayName ?? data.suggested} data-filter="name" autocomplete="name" />
		</div>
		<div class="field"><label for="birthDate">Tanggal lahir</label><DateTime id="birthDate" name="birthDate" mode="date" required bind:value={birthDate} placeholder="Pilih tanggal" /></div>
		<div class="field"><label for="gender">Jenis kelamin</label><Select id="gender" name="gender" required options={genders} bind:value={gender} placeholder="Pilih" /></div>
		<PlacePicker countries={data.countries} bind:country bind:city />
		<p class="hint">Nomor WhatsApp, foto profil dan banner bisa ditambahkan nanti di halaman profil.</p>
		<button class="btn primary">Lanjut</button>
	</form>
</main>

<style>
	.wrap { max-width: 560px; margin: 0 auto; padding: var(--space-12) var(--space-4); display: grid; gap: var(--space-4); }
	form { display: grid; gap: var(--space-4); }
</style>
