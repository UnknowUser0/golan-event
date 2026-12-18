<script lang="ts">
	import Disclosure from '@golan/ui/Disclosure.svelte';
	import Doc from '#lib/components/Doc.svelte';
	import Icon from '@golan/ui/Icon.svelte';
</script>

<Doc title="Pusat bantuan" lead="Jawaban untuk pertanyaan yang paling sering muncul." icon="help">
	<h2>Membeli tiket</h2>
	<Disclosure class="card q" title="Bagaimana cara membeli tiket?"><p>Pilih acara, pilih jenis tiket dan jumlahnya, lalu bayar dengan QRIS. Kamu perlu masuk dengan akun Google dulu.</p></Disclosure>
	<Disclosure class="card q" title="Apa itu ruang tunggu?"><p>Untuk acara yang sangat diminati, semua pembeli masuk antrean lebih dulu. Urutan diundi saat penjualan dibuka, jadi tidak ada keuntungan dari memuat ulang halaman. Biarkan halaman terbuka; ia maju sendiri.</p></Disclosure>
	<Disclosure class="card q" title="Berapa lama saya punya waktu untuk membayar?"><p>Hitung mundur tampil di halaman pembayaran. Selama waktunya belum habis, kursimu ditahan. Setelah habis, pesanan dibatalkan dan kursi kembali dijual.</p></Disclosure>
	<Disclosure class="card q" title="Pembayaran sudah masuk tapi tiket belum muncul."><p>Halaman pesanan memeriksa status otomatis tiap beberapa detik. Tunggu sebentar dan biarkan halaman terbuka. Jika kuota ternyata sudah habis saat pembayaranmu masuk, dananya dikembalikan ke metode pembayaran yang kamu pakai.</p></Disclosure>
	<Disclosure class="card q" title="Bisakah saya mengirim tiket ke teman?"><p>Bisa. Buka tiketnya, pilih Kirim tiket ke teman, dan tulis email Google temannya. Setelah dia menerima, kode lamamu langsung tidak berlaku.</p></Disclosure>
	<h2>Di pintu masuk</h2>
	<Disclosure class="card q" title="Mengapa QR tiket berganti terus?"><p>Agar tangkapan layar tidak bisa dipakai. Cincin di sekeliling QR menyusut selama kode itu berlaku; petugas bisa melihat bahwa kodenya hidup.</p></Disclosure>
	<Disclosure class="card q" title="Bagaimana kalau ponsel saya mati atau tidak ada sinyal?"><p>QR dibuat di ponselmu tanpa perlu internet, tetapi baterai tetap dibutuhkan. Bawa pengisi daya atau power bank, dan naikkan kecerahan layar.</p></Disclosure>
	<h2>Penyelenggara</h2>
	<Disclosure class="card q" title="Bagaimana mulai menjual tiket?"><p>Buat organisasi, buat acara beserta jenis tiketnya, lalu tayangkan. Acara gratis bisa tayang langsung; untuk tiket berbayar, organisasi harus terverifikasi (KYC) dulu.</p></Disclosure>
	<Disclosure class="card q" title="Kapan dana bisa dicairkan?"><p>Dana tertahan sampai acara selesai ditambah masa tahan yang ditetapkan admin, lalu menjadi saldo yang bisa ditarik ke rekening yang sudah didaftarkan. Jadwal dan batas pengajuan tampil di halaman Keuangan.</p></Disclosure>
	<Disclosure class="card q" title="Bagaimana staf saya memindai tiket?"><p>Tambahkan mereka sebagai staf check-in di halaman Tim. Mereka memindai dari aplikasi Golan Event; hasilnya tersimpan dan terkirim saat sinyal kembali.</p></Disclosure>
</Doc>

<style>
	:global(.q .hd) { padding: var(--space-4); min-height: 56px; font-weight: var(--weight-bold); }
	:global(.q .in) { padding-inline: var(--space-4); }
	:global(.q) { padding: 0; margin-top: var(--space-3); }
</style>
