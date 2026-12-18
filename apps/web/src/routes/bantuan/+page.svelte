<script lang="ts">
	import Doc from '#lib/components/Doc.svelte';
	import Icon from '@golan/ui/Icon.svelte';
</script>

<Doc title="Pusat bantuan" lead="Jawaban untuk pertanyaan yang paling sering muncul." icon="help">
	<h2>Membeli tiket</h2>
	<details class="card q"><summary><span>Bagaimana cara membeli tiket?</span><Icon name="chevron" size={18} /></summary><p>Pilih acara, pilih jenis tiket dan jumlahnya, lalu bayar dengan QRIS. Kamu perlu masuk dengan akun Google dulu.</p></details>
	<details class="card q"><summary><span>Apa itu ruang tunggu?</span><Icon name="chevron" size={18} /></summary><p>Untuk acara yang sangat diminati, semua pembeli masuk antrean lebih dulu. Urutan diundi saat penjualan dibuka, jadi tidak ada keuntungan dari memuat ulang halaman. Biarkan halaman terbuka; ia maju sendiri.</p></details>
	<details class="card q"><summary><span>Berapa lama saya punya waktu untuk membayar?</span><Icon name="chevron" size={18} /></summary><p>Hitung mundur tampil di halaman pembayaran. Selama waktunya belum habis, kursimu ditahan. Setelah habis, pesanan dibatalkan dan kursi kembali dijual.</p></details>
	<details class="card q"><summary><span>Pembayaran sudah masuk tapi tiket belum muncul.</span><Icon name="chevron" size={18} /></summary><p>Halaman pesanan memeriksa status otomatis tiap beberapa detik. Tunggu sebentar dan biarkan halaman terbuka. Jika kuota ternyata sudah habis saat pembayaranmu masuk, dananya dikembalikan ke metode pembayaran yang kamu pakai.</p></details>
	<details class="card q"><summary><span>Bisakah saya mengirim tiket ke teman?</span><Icon name="chevron" size={18} /></summary><p>Bisa. Buka tiketnya, pilih Kirim tiket ke teman, dan tulis email Google temannya. Setelah dia menerima, kode lamamu langsung tidak berlaku.</p></details>
	<h2>Di pintu masuk</h2>
	<details class="card q"><summary><span>Mengapa QR tiket berganti terus?</span><Icon name="chevron" size={18} /></summary><p>Agar tangkapan layar tidak bisa dipakai. Cincin di sekeliling QR menyusut selama kode itu berlaku; petugas bisa melihat bahwa kodenya hidup.</p></details>
	<details class="card q"><summary><span>Bagaimana kalau ponsel saya mati atau tidak ada sinyal?</span><Icon name="chevron" size={18} /></summary><p>QR dibuat di ponselmu tanpa perlu internet, tetapi baterai tetap dibutuhkan. Bawa pengisi daya atau power bank, dan naikkan kecerahan layar.</p></details>
	<h2>Penyelenggara</h2>
	<details class="card q"><summary><span>Bagaimana mulai menjual tiket?</span><Icon name="chevron" size={18} /></summary><p>Buat organisasi, buat acara beserta jenis tiketnya, lalu tayangkan. Acara gratis bisa tayang langsung; untuk tiket berbayar, organisasi harus terverifikasi (KYC) dulu.</p></details>
	<details class="card q"><summary><span>Kapan dana bisa dicairkan?</span><Icon name="chevron" size={18} /></summary><p>Dana tertahan sampai acara selesai ditambah masa tahan yang ditetapkan admin, lalu menjadi saldo yang bisa ditarik ke rekening yang sudah didaftarkan. Jadwal dan batas pengajuan tampil di halaman Keuangan.</p></details>
	<details class="card q"><summary><span>Bagaimana staf saya memindai tiket?</span><Icon name="chevron" size={18} /></summary><p>Tambahkan mereka sebagai staf check-in di halaman Tim. Mereka memindai dari aplikasi Golan Event; hasilnya tersimpan dan terkirim saat sinyal kembali.</p></details>
</Doc>

<style>
	.q { padding: 0; margin-top: var(--space-3); }
	.q summary { display: flex; justify-content: space-between; align-items: center; gap: var(--space-3); padding: var(--space-4); font-weight: var(--weight-bold); list-style: none; min-height: 56px; }
	.q summary::-webkit-details-marker { display: none; }
	.q summary :global(.ico) { transition: transform var(--duration-base) var(--ease-out); }
	.q[open] summary :global(.ico) { transform: rotate(180deg); }
	.q p { padding: 0 var(--space-4) var(--space-4); margin: 0; }
</style>
