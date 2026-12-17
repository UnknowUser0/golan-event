<script lang="ts">
	import { page } from '$app/state';
</script>

<div class="card">
	<h1>{page.status === 404 ? 'Halaman tidak ditemukan' : 'Ada yang tidak beres'}</h1>
	<p>{page.error?.message}</p>
	<a class="btn" href="/">Kembali ke beranda</a>
</div>
