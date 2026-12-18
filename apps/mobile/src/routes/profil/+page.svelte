<script lang="ts">
	import { invalidateAll } from '$app/navigation';
	import { friendly } from '#lib/api.ts';
	import { logto, signIn, signOut } from '#lib/auth.ts';
	import * as gate from '#lib/gate.ts';
	import { unregister } from '#lib/push.ts';
	import * as tickets from '#lib/tickets.ts';
	import ThemeToggle from '@golan/ui/ThemeToggle.svelte';
	let { data } = $props();

	let busy = $state(false);
	let error = $state('');
	let signedIn = $state(false);
	$effect(() => {
		data; // rerun after sign-in or sign-out
		logto.isAuthenticated().then((v) => (signedIn = v));
	});

	async function start() {
		busy = true;
		error = '';
		try {
			await signIn(); // opens the browser; the deep link finishes it
		} catch (e) {
			error = friendly(e);
		} finally {
			busy = false;
		}
	}

	async function leave() {
		// Scans waiting to upload exist nowhere else: losing them would let
		// the same ticket in twice.
		if (gate.anyPending()) {
			error = 'Masih ada hasil check-in yang belum terkirim. Buka Mode panitia dan kirim dulu saat ada sinyal.';
			return;
		}
		busy = true;
		await unregister();
		tickets.forget();
		gate.forget();
		await signOut().catch(() => {}); // local state is gone either way
		busy = false;
		await invalidateAll();
	}
</script>

<div class="row head"><h1>Profil</h1><ThemeToggle /></div>
{#if error || data.error}<p class="alert error" role="alert">{error || data.error}</p>{/if}

{#if signedIn}
	<section class="card stack">
		{#if data.me}
			<div class="row">
				{#if data.me.picture}<img src={data.me.picture} alt="" class="avatar" referrerpolicy="no-referrer" />{/if}
				<div><strong>{data.me.name}</strong><br /><span class="muted">{data.me.email}</span></div>
			</div>
		{/if}
		<p class="hint">Pengingat war ticket dan kabar pesanan dikirim lewat notifikasi HP.</p>
	</section>
	<a class="card row link" href="/panitia">
		<span class="grow"><strong>Mode panitia</strong><br /><span class="muted">Pindai tiket di pintu masuk, juga tanpa sinyal.</span></span>
		<span aria-hidden="true">›</span>
	</a>
	<button class="btn ghost" onclick={leave} disabled={busy}>Keluar</button>
{:else}
	<section class="card stack">
		<p>Masuk untuk melihat tiket, menerima pengingat, dan memindai tiket sebagai panitia.</p>
		<button class="btn" onclick={start} disabled={busy}>{busy ? 'Membuka…' : 'Masuk dengan Google'}</button>
	</section>
{/if}

<style>
	.head { justify-content: space-between; }
	.avatar { width: 48px; height: 48px; border-radius: 50%; }
	.link { color: inherit; text-decoration: none; min-height: var(--tap-min); }
	.grow { flex: 1; }
</style>
