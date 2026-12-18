// One list feeds the visible FAQ and its FAQPage JSON-LD, so they cannot drift apart.
// Policy answers (refund, cancellation) are drafts: check them against the Syarat page before launch.
export const faq: [question: string, answer: string][] = [
	['Apa itu ruang tunggu?', 'Untuk acara yang sangat diminati, semua pembeli masuk antrean lebih dulu dan urutannya diundi. Biarkan halaman terbuka, ia maju sendiri.'],
	['Berapa lama saya punya waktu untuk membayar?', 'Hitungan mundur tampil di halaman pembayaran. Selama belum habis, kursimu ditahan. Setelahnya pesanan dibatalkan dan kursi dijual lagi.'],
	['Saya sudah membayar tapi tiket belum muncul.', 'Halaman pesanan memeriksa status tiap beberapa detik. Tunggu sebentar dan biarkan terbuka. Jika kuota ternyata habis saat pembayaranmu masuk, dananya dikembalikan otomatis.'],
	['Apakah tiket bisa dikembalikan (refund)?', 'Dana dikembalikan otomatis jika kuota habis saat pembayaranmu masuk. Untuk alasan lain, ketentuannya ada di halaman Syarat layanan dan mengikuti kebijakan penyelenggara acara.'],
	['Bagaimana kalau acara dibatalkan atau diundur?', 'Statusnya tampil di halaman acara. Penyelenggara yang memutuskan pembatalan atau jadwal baru, dan ketentuan pengembalian dana mengikuti halaman Syarat layanan.'],
	['Apakah ada biaya tambahan saat membayar?', 'Rincian harga, potongan promo, dan total yang harus dibayar tampil di halaman pembayaran sebelum kamu membayar. Tidak ada angka yang muncul setelahnya.'],
	['Berapa tiket yang boleh saya beli?', 'Tiap jenis tiket punya batas pembelian per akun. Batasnya tertulis di halaman acara.'],
	['Adakah batas usia?', 'Batas usia ditentukan penyelenggara dan tertulis di deskripsi acara. Baca dulu sebelum membeli.'],
	['Bisakah saya mengirim tiket ke teman?', 'Bisa. Buka tiketnya, pilih kirim ke teman, dan tulis email Google temannya. Setelah dia menerima, kodemu tidak berlaku lagi.'],
	['Bagaimana kalau ponsel saya mati di pintu masuk?', 'QR dibuat di ponselmu tanpa internet, tetapi baterai tetap dibutuhkan. Bawa power bank dan naikkan kecerahan layar.'],
	['Ke mana saya bertanya kalau ada masalah?', 'Buka halaman Bantuan. Sertakan nomor pesananmu supaya cepat dicek.']
];

export const faqJsonLd = () => ({
	'@context': 'https://schema.org',
	'@type': 'FAQPage',
	mainEntity: faq.map(([q, a]) => ({ '@type': 'Question', name: q, acceptedAnswer: { '@type': 'Answer', text: a } }))
});
