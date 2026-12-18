<script lang="ts">
	import Doc from '#lib/components/Doc.svelte';
	import Icon from '@golan/ui/Icon.svelte';
	import { reveal } from '@golan/ui/motion';
	const v = [
		{ icon: 'users', t: 'Adil', d: 'Acara yang ramai memakai ruang tunggu. Urutan diundi, jadi cepat-cepatan klik tidak menang.' },
		{ icon: 'qr', t: 'Sederhana', d: 'Bayar dengan QRIS dari aplikasi bank atau e-wallet mana pun. Harga yang tampil adalah harga akhir.' },
		{ icon: 'shield', t: 'Aman', d: 'QR tiket berganti tiap 30 detik. Tangkapan layar dan salinan tidak bisa dipakai masuk.' }
	];
</script>

<Doc title="Tiket acara tanpa drama" lead="Golan Event membuat membeli dan menjual tiket terasa tenang, bahkan saat ribuan orang membuka halaman yang sama." icon="sparkle">
	<div class="vals">
		{#each v as x, i}
			<article class="card" use:reveal={{ delay: i * 90 }}>
				<span class="vi"><Icon name={x.icon} size={22} /></span>
				<h2>{x.t}</h2>
				<p>{x.d}</p>
			</article>
		{/each}
	</div>
	<h2>Untuk penyelenggara</h2>
	<p>Dasbor penjualan langsung, check-in dengan pemindai yang tetap jalan saat sinyal hilang, dan pencairan dana yang jadwalnya jelas. Kamu menetapkan harga dan kuota; biaya platform dipotong dari penjualan, pembeli tidak dikenai biaya tambahan.</p>
	<p><a class="btn big" href="/penyelenggara">Mulai jual tiket <Icon name="arrow-right" size={20} /></a></p>
</Doc>

<style>
	.vals { display: grid; gap: var(--space-4); grid-template-columns: repeat(auto-fit, minmax(200px, 1fr)); }
	.vi { width: 48px; height: 48px; border-radius: 50%; display: grid; place-items: center; background: var(--color-primary-soft); color: var(--color-on-primary-soft); margin-bottom: var(--space-3); }
	.vals h2 { margin-top: 0; }
</style>
