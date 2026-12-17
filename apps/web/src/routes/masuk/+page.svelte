<script lang="ts">
	import { page } from '$app/state';
	const back = $derived(page.url.searchParams.get('kembali') ?? '/');
</script>

<svelte:head><title>Masuk · Golan Event</title></svelte:head>

<section class="wrap stack" style="max-width: 28rem">
	<h1>Masuk dulu, yuk</h1>
	<p class="hint">Kami pakai akun Google supaya kamu tidak perlu mengingat kata sandi baru.</p>
	<form method="POST" action="?kembali={encodeURIComponent(back)}">
		<button class="btn">Masuk dengan Google</button>
	</form>
</section>
