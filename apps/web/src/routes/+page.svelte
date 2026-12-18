<script lang="ts">
	import EventCard from '@golan/ui/EventCard.svelte';
	import Icon from '@golan/ui/Icon.svelte';
	import Words from '@golan/ui/Words.svelte';
	import Logo from '@golan/ui/Logo.svelte';
	import { reveal } from '@golan/ui/motion';
	import { collage } from '@golan/ui/images';
	let { data } = $props();
	const cats = [
		{ name: 'Musik', icon: 'music' },
		{ name: 'Seminar', icon: 'mic' },
		{ name: 'Kuliner', icon: 'coffee' },
		{ name: 'Festival', icon: 'star' }
	];
	const notes = [
		{ n: 'langkah 1', t: 'Antre', d: 'Urutan diundi saat penjualan dibuka, jadi tidak perlu adu cepat atau refresh.', live: 'antreanmu: 1.284', c: 'sun' },
		{ n: 'langkah 2', t: 'Bayar', d: 'Kursimu ditahan selama hitungan mundur. Bayar pakai QRIS dari aplikasi mana pun.', live: 'sisa waktu: 14:32', c: 'pink' },
		{ n: 'langkah 3', t: 'Masuk', d: 'Tunjukkan QR yang berganti tiap 30 detik. Tangkapan layar dan salinan ditolak.', live: 'berganti tiap 30 dtk', c: 'biru' }
	];
	const perks = [
		{ t: 'Dasbor penjualan langsung', d: 'Pesanan masuk terlihat saat itu juga, lengkap dengan sisa kuota.' },
		{ t: 'Check in tanpa sinyal', d: 'Pemindai tetap bekerja offline dan menyinkron saat tersambung.' },
		{ t: 'Pencairan jelas jadwalnya', d: 'Tanggal, batas pengajuan, dan saldo ada di satu halaman.' },
		{ t: 'Tim dengan peran', d: 'Pemilik, keuangan, dan staf check in hanya melihat yang perlu.' }
	];
	const faq = [
		['Apa itu ruang tunggu?', 'Untuk acara yang sangat diminati, semua pembeli masuk antrean lebih dulu dan urutannya diundi. Biarkan halaman terbuka, ia maju sendiri.'],
		['Berapa lama saya punya waktu untuk membayar?', 'Hitungan mundur tampil di halaman pembayaran. Selama belum habis, kursimu ditahan. Setelahnya pesanan dibatalkan dan kursi dijual lagi.'],
		['Saya sudah membayar tapi tiket belum muncul.', 'Halaman pesanan memeriksa status tiap beberapa detik. Tunggu sebentar dan biarkan terbuka. Jika kuota ternyata habis saat pembayaranmu masuk, dananya dikembalikan.'],
		['Bisakah saya mengirim tiket ke teman?', 'Bisa. Buka tiketnya, pilih kirim ke teman, dan tulis email Google temannya. Setelah dia menerima, kodemu tidak berlaku lagi.'],
		['Bagaimana kalau ponsel saya mati di pintu masuk?', 'QR dibuat di ponselmu tanpa internet, tetapi baterai tetap dibutuhkan. Bawa power bank dan naikkan kecerahan layar.']
	];
</script>

<svelte:head><title>Golan Event: tiket acara tanpa drama</title></svelte:head>

<section class="hero">
	<div class="copy">
		<h1><Words text="Cari acara. Ajak geng. Gas." /></h1>
		<p class="lead enter" style="--d:450ms">Tiket aman anti calo, QR-nya berganti tiap 30 detik.</p>
		<form class="search enter" style="--d:600ms" method="GET" action="/cari" role="search">
			<label class="sr-only" for="q">Cari acara</label>
			<Icon name="search" size={20} />
			<input id="q" name="q" type="search" placeholder="Konser, workshop, atau kota" maxlength="200" autocomplete="off" />
			<button class="btn">Cari acara</button>
		</form>
	</div>
	<div class="col" aria-hidden="true">
		<div class="pol p1 drift" style="--dy:-26px"><img src={collage.festival} alt="" width="720" height="480" fetchpriority="high" /><span class="hand cap">akhir tahun wajib</span></div>
		<div class="pol p2 drift" style="--dy:-60px"><img src={collage.konser} alt="" width="720" height="480" fetchpriority="high" /><span class="hand cap">teriak sampai serak</span></div>
		<div class="pol p3 drift" style="--dy:-14px"><img src={collage.jazz} alt="" width="720" height="480" /><span class="hand cap">healing sore</span></div>
		<span class="stk s1">Tiket aman, anti calo</span>
		<span class="stk s2">Bayar pakai QRIS</span>
		<span class="stk s3"><Logo size={52} word={false} /></span>
	</div>
</section>

<nav class="cats" aria-label="Kategori">
	{#each cats as c, i}
		<a class="cat" href="/cari?kategori={encodeURIComponent(c.name)}" use:reveal={{ delay: i * 70 }}>
			<span class="ci"><Icon name={c.icon} size={22} /></span>{c.name}
		</a>
	{/each}
</nav>

{#if data.forYou}
	{#await data.forYou then fy}
		{#if fy.hits.length}
			<section aria-labelledby="untukmu" class="sec">
				<div class="hd"><h2 id="untukmu" class="hl" use:reveal>Untukmu</h2><span class="hand note" aria-hidden="true">mirip yang pernah kamu ikuti</span></div>
				<div class="grid">
					{#each fy.hits as h, i (h.id)}
						<div use:reveal={{ delay: i * 80 }}><EventCard event={h} cover={fy.covers[h.coverMediaId]?.card} /></div>
					{/each}
				</div>
			</section>
		{/if}
	{/await}
{/if}

<section class="sec" aria-labelledby="semua">
	<div class="hd"><h2 id="semua" class="hl" use:reveal>Acara terbaru{data.city ? ` di ${data.city}` : ''}</h2><span class="hand note" aria-hidden="true">tempel di tembok kamar</span></div>
	{#if data.events.length}
		<div class="grid">
			{#each data.events as ev, i (ev.id)}
				<div use:reveal={{ delay: (i % 4) * 80 }}><EventCard event={ev} cover={data.covers[ev.coverMediaId]?.card} /></div>
			{/each}
		</div>
		{#if data.next}
			<p class="more"><a class="btn soft" href="?{new URLSearchParams({ ...(data.city ? { kota: data.city } : {}), halaman: data.next })}">Lihat lebih banyak <Icon name="arrow-right" size={18} /></a></p>
		{/if}
	{:else}
		<div class="card empty" use:reveal>
			<Icon name="calendar" size={32} />
			<p>Belum ada acara{data.city ? ` di ${data.city}` : ''}. Coba kota lain, atau cek lagi nanti.</p>
		</div>
	{/if}
</section>

<section class="sec" aria-labelledby="cara">
	<div class="hd"><h2 id="cara" class="hl" use:reveal>Tiga langkah, tanpa drama</h2></div>
	<ol class="notes">
		{#each notes as s, i}
			<li class="sticky {s.c}" use:reveal={{ delay: i * 110 }}>
				<span class="hand n">{s.n}</span>
				<h3 class="display">{s.t}</h3>
				<p>{s.d}</p>
				<span class="hand val">{s.live}</span>
			</li>
		{/each}
	</ol>
</section>

<section class="sec org" aria-labelledby="jual" use:reveal>
	<span class="stk s4">Untuk penyelenggara</span>
	<div>
		<h2 id="jual" class="hl">Punya acara? Jual tiketnya di sini.</h2>
		<p class="lede">Buka halaman acara, atur tiket dan harga, lalu tayangkan.</p>
		<a class="btn sun big" href="/penyelenggara">Mulai jual tiket</a>
	</div>
	<dl>
		{#each perks as p}<div><dt>{p.t}</dt><dd>{p.d}</dd></div>{/each}
	</dl>
</section>

<section class="sec faq" aria-labelledby="faq">
	<h2 id="faq" class="hl" use:reveal>Yang sering ditanyakan</h2>
	<div class="qa" use:reveal={{ delay: 100 }}>
		{#each faq as [q, a], i}
			<details open={i === 0}><summary>{q}<Icon name="plus" size={20} /></summary><p>{a}</p></details>
		{/each}
	</div>
</section>

<section class="end" use:reveal>
	<div class="art spin-on-scroll" aria-hidden="true"><Logo size={340} word={false} mono /></div>
	<h2 class="hl">Acara berikutnya menunggumu.</h2>
	<form class="search" method="GET" action="/cari" role="search">
		<label class="sr-only" for="q2">Cari acara</label>
		<Icon name="search" size={20} />
		<input id="q2" name="q" type="search" placeholder="Konser, workshop, atau kota" maxlength="200" autocomplete="off" />
		<button class="btn">Cari acara</button>
	</form>
</section>

<style>
	.hl { font-size: clamp(2.2rem, 5.4vw, 4.2rem); line-height: 0.95; letter-spacing: -0.04em; }
	/* ---- hero: copy on the left, a collage of three polaroids on the right ---- */
	.hero { display: grid; grid-template-columns: minmax(0, 1fr) minmax(0, 1fr); gap: var(--space-8); align-items: center; padding-block: var(--space-6) var(--space-12); }
	.hero h1 { font-size: clamp(3rem, 7.4vw, 6.4rem); line-height: 0.95; letter-spacing: -0.045em; margin-bottom: var(--space-4); }
	.lead { font-size: var(--text-lg); max-width: 26rem; margin-bottom: var(--space-6); }
	.search { display: flex; align-items: center; gap: var(--space-2); background: var(--color-surface); color: var(--color-text-muted); border: 2px solid var(--color-text); border-radius: var(--radius-pill); padding: 6px 6px 6px var(--space-4); max-width: 34rem; }
	.search:focus-within { outline: 3px solid var(--color-focus); outline-offset: 3px; }
	.search input { border: 0; background: transparent; box-shadow: none !important; min-height: 44px; padding-inline: var(--space-2); }
	.search .btn { flex: none; }
	.col { position: relative; height: 600px; }
	.pol {
		position: absolute; background: var(--color-surface); padding: 11px 11px 10px;
		box-shadow: 0 18px 30px -18px rgb(14 19 48 / 0.55), 0 0 0 1px rgb(14 19 48 / 0.06);
		transition: rotate 0.6s var(--ease-out);
		animation: golan-drop 0.9s var(--ease-out) both; animation-delay: var(--d, 0ms);
	}
	.pol::before { content: ''; position: absolute; top: -13px; left: 50%; width: 82px; height: 26px; margin-left: -41px; background: rgb(245 183 0 / 0.78); rotate: -3deg; }
	.pol img { width: 100%; height: auto; aspect-ratio: 1 / 0.9; object-fit: cover; }
	.cap { display: block; text-align: center; font-size: 1.7rem; padding-top: 8px; }
	.p1 { width: 250px; left: 0; top: 24px; rotate: -6deg; --d: 200ms; }
	.p2 { width: 270px; right: 0; top: 0; rotate: 5deg; --d: 320ms; }
	.p3 { width: 250px; left: 150px; bottom: 0; rotate: -2deg; --d: 440ms; }
	.col:hover .pol { rotate: 0deg; }
	.stk {
		position: absolute; z-index: 1; display: grid; place-items: center; text-align: center; font-weight: var(--weight-extrabold); line-height: 1.05;
		border: 3px solid var(--color-surface); box-shadow: 0 8px 14px -8px rgb(14 19 48 / 0.5); color: var(--tinta);
		animation: golan-pop-in 0.6s var(--ease-out) both; animation-delay: 700ms;
	}
	.s1 { width: 124px; height: 124px; border-radius: 50%; background: var(--merah-muda); right: 0; bottom: 64px; rotate: 10deg; padding: 12px; font-size: 1.05rem; }
	.s2 { padding: 10px 18px; border-radius: var(--radius-pill); background: var(--kuning); left: 0; bottom: 118px; rotate: -8deg; }
	.s3 { width: 80px; height: 80px; border-radius: 50%; background: #fff; right: 150px; top: -22px; rotate: -12deg; }
	@keyframes golan-drop { from { opacity: 0; scale: 0.9; } to { opacity: 1; scale: 1; } }
	@keyframes golan-pop-in { from { opacity: 0; scale: 0.4; } to { opacity: 1; scale: 1; } }
	/* the collage drifts at three speeds as the page scrolls (compositor-only: translate) */
	@supports (animation-timeline: scroll()) {
		.drift { animation: golan-drop 0.9s var(--ease-out) var(--d, 0ms) both, golan-drift linear both; animation-timeline: auto, scroll(root); animation-range: normal, 0 80vh; }
		@keyframes golan-drift { to { translate: 0 var(--dy); } }
	}
	/* ---- categories ---- */
	.cats { display: grid; grid-template-columns: repeat(4, 1fr); gap: var(--space-3); margin-bottom: var(--space-8); }
	.cat { display: flex; align-items: center; gap: var(--space-3); padding: var(--space-3) var(--space-4); border-radius: var(--radius-pill); background: var(--color-surface); border: 2px solid var(--color-text); color: var(--color-text); font-weight: var(--weight-bold); text-decoration: none; transition: transform var(--duration-base) var(--ease-out), box-shadow var(--duration-base) var(--ease-out); }
	.cat:hover { transform: translateY(-3px) rotate(-1deg); box-shadow: 0 6px 0 -2px var(--color-text); }
	.ci { width: 40px; height: 40px; border-radius: 50%; display: grid; place-items: center; background: var(--kuning); color: var(--tinta); flex: none; }
	.cat:nth-child(2) .ci { background: var(--merah-muda); }
	.cat:nth-child(3) .ci { background: var(--oranye); }
	.cat:nth-child(4) .ci { background: var(--biru); color: #fff; }
	/* ---- sections ---- */
	.sec { margin-block: var(--space-16); }
	.hd { display: flex; align-items: end; justify-content: space-between; gap: var(--space-4); margin-bottom: var(--space-8); }
	.hd h2 { margin: 0; }
	.note { font-size: 1.9rem; color: var(--color-link); rotate: -3deg; white-space: nowrap; }
	.more { text-align: center; margin-top: var(--space-8); }
	.empty { display: grid; place-items: center; gap: var(--space-3); padding: var(--space-12); text-align: center; color: var(--color-text-muted); }
	/* ---- sticky notes (rotate is its own property, so the reveal's transform never fights it) ---- */
	.notes { list-style: none; margin: 0; padding: var(--space-2) 0 0; display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: var(--space-8); }
	.sticky { position: relative; padding: 36px 28px 28px; min-height: 300px; color: var(--tinta); box-shadow: 0 18px 26px -20px rgb(14 19 48 / 0.7); }
	.sticky::before { content: ''; position: absolute; top: -12px; left: 50%; width: 76px; height: 26px; margin-left: -38px; background: rgb(255 255 255 / 0.6); rotate: 2deg; }
	.sticky:nth-child(1) { rotate: -2deg; } .sticky:nth-child(2) { rotate: 1.5deg; } .sticky:nth-child(3) { rotate: -1deg; }
	.sticky.sun { background: var(--kuning); } .sticky.pink { background: var(--merah-muda); } .sticky.biru { background: var(--biru); color: #fff; }
	.sticky .n { font-size: 1.7rem; opacity: 0.8; }
	.sticky h3 { font-size: 2.7rem; margin: 4px 0 8px; line-height: 1; }
	.sticky p { max-width: 26ch; }
	.sticky .val { font-size: 2.3rem; display: block; margin-top: var(--space-4); }
	/* ---- organizer ---- */
	.org { position: relative; display: grid; grid-template-columns: minmax(0, 1fr) minmax(0, 1fr); gap: var(--space-12); background: var(--tinta); color: #fff; border-radius: 32px; padding: clamp(var(--space-6), 5vw, var(--space-16)); }
	.org h2 { color: #fff; }
	.lede { font-size: var(--text-lg); max-width: 26ch; margin: var(--space-4) 0 var(--space-6); opacity: 0.9; }
	.org dl { display: grid; gap: var(--space-4); margin: 0; align-content: start; }
	.org dt { font-family: var(--font-display); font-weight: var(--weight-extrabold); font-size: 1.3rem; letter-spacing: -0.02em; }
	.org dd { margin: 0; opacity: 0.8; max-width: 38ch; }
	.s4 { right: 36px; top: -20px; padding: 9px 18px; border-radius: var(--radius-pill); background: var(--merah-muda); rotate: 5deg; border-color: var(--color-bg); }
	/* ---- FAQ ---- */
	.faq { display: grid; grid-template-columns: minmax(0, 0.8fr) minmax(0, 1.2fr); gap: var(--space-12); align-items: start; }
	.qa details { border-top: 2px solid var(--color-text); padding: var(--space-4) 0; }
	.qa details:last-child { border-bottom: 2px solid var(--color-text); }
	.qa summary { display: flex; justify-content: space-between; align-items: center; gap: var(--space-4); list-style: none; cursor: pointer; font-weight: var(--weight-extrabold); font-size: var(--text-lg); }
	.qa summary::-webkit-details-marker { display: none; }
	.qa summary :global(svg) { transition: rotate var(--duration-base) var(--ease-out); flex: none; }
	.qa details[open] summary :global(svg) { rotate: 45deg; }
	.qa details p { margin: var(--space-2) 0 0; color: var(--color-text-muted); max-width: 56ch; }
	/* ---- closing ---- */
	.end { position: relative; overflow: hidden; margin-block: var(--space-16) 0; padding: clamp(var(--space-8), 6vw, 5.5rem); background: var(--merah-muda); color: var(--tinta); border: 3px solid var(--tinta); border-radius: 36px; }
	.end h2 { font-size: clamp(2.8rem, 7.4vw, 6.4rem); max-width: 12ch; margin-bottom: var(--space-6); }
	.end .search { border-color: var(--tinta); position: relative; }
	.art { position: absolute; right: -60px; bottom: -70px; color: var(--tinta); pointer-events: none; rotate: 14deg; }
	@supports (animation-timeline: view()) {
		.spin-on-scroll { animation: golan-turn linear both; animation-timeline: view(); animation-range: entry 0% exit 100%; }
		@keyframes golan-turn { from { rotate: -30deg; } to { rotate: 80deg; } }
	}
	@media (max-width: 860px) {
		.hero, .org, .faq, .notes { grid-template-columns: minmax(0, 1fr); }
		.col { height: 500px; }
		.p1 { width: 190px; } .p2 { width: 210px; } .p3 { width: 190px; left: 100px; }
		.s3 { right: 90px; }
		.cats { grid-template-columns: repeat(2, 1fr); }
		.hd { flex-direction: column; align-items: start; gap: var(--space-2); }
	}
</style>
