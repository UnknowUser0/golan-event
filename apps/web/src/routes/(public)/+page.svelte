<script lang="ts">
	// One copy of the marquee must be wider than the screen, so a short list is repeated.
	const loopOf = <T,>(xs: T[]) => (xs.length ? Array.from({ length: Math.ceil(8 / xs.length) * xs.length }, (_, i) => xs[i % xs.length]) : xs);
	import Disclosure from '@golan/ui/Disclosure.svelte';
	import EventCard from '@golan/ui/EventCard.svelte';
	import Icon from '@golan/ui/Icon.svelte';
	import Words from '@golan/ui/Words.svelte';
	import Logo from '@golan/ui/Logo.svelte';
	import { countup, reveal } from '@golan/ui/motion';
	import { collage, heroPhoto } from '@golan/ui/images';
	import { formatRupiah } from '@golan/ui/format';
	import { feeFor } from '#lib/admin.ts';
	import { faq, faqJsonLd } from '#lib/faq.ts';
	import Seo from '#lib/Seo.svelte';
	let { data } = $props();
	const loop = $derived(loopOf(data.partners));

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
	const safe = [
		{ icon: 'shield', t: 'Antrean diundi', d: 'Di ruang tunggu, urutan diundi, jadi bukan yang paling cepat klik yang dapat.' },
		{ icon: 'qr', t: 'QR yang berganti', d: 'Kodenya berubah tiap 30 detik, jadi tangkapan layar tidak bisa dipakai orang lain.' },
		{ icon: 'mail', t: 'Tiket di email Google-mu', d: 'Tiket terkait ke akun Google yang kamu pakai masuk, bukan ke nomor yang bisa dipindah-pindah.' },
		{ icon: 'wallet', t: 'Kuota habis, uang kembali', d: 'Kalau kuota ternyata habis saat pembayaranmu masuk, dananya dikembalikan otomatis.' }
	];
	const steps = [
		{ t: 'Daftar', d: 'Masuk dengan Google, lalu buat organisasimu.' },
		{ t: 'Verifikasi', d: 'Kirim dokumen identitas penyelenggara untuk diperiksa.' },
		{ t: 'Tayangkan', d: 'Atur tiket dan harga, lalu tekan tayang.' }
	];
	const perks = [
		{ t: 'Dasbor penjualan langsung', d: 'Pesanan masuk terlihat saat itu juga, lengkap dengan sisa kuota.' },
		{ t: 'Check in tanpa sinyal', d: 'Pemindai tetap bekerja offline dan menyinkron saat tersambung.' }
	];

	// Real numbers from what is on the page; each block hides itself when there is nothing to show.
	const stats = $derived(
		data.events.length
			? [
					{ n: data.events.length, plus: !!data.next, label: 'acara sedang tayang' },
					{ n: new Set(data.events.map((e) => e.venue?.city).filter(Boolean)).size, plus: false, label: 'kota' },
					{ n: new Set(data.events.map((e) => e.organizationId)).size, plus: false, label: 'penyelenggara' }
				].filter((s) => s.n > 0)
			: []
	);
	// Worked example for organizers: the numbers come from config (data.fees), the sample sales are illustrative.
	const ex = $derived.by(() => {
		if (!data.fees) return null;
		const price = 150_000;
		const qty = 100;
		const gross = price * qty;
		const fee = feeFor(gross, qty, data.fees.bps, data.fees.flat);
		return { price, qty, gross, fee, net: gross - fee };
	});
	const pct = (bps: number) => String(bps / 100).replace('.', ',');
	const initials = (n: string) => n.split(/\s+/).slice(0, 2).map((w) => w[0]).join('').toUpperCase();
	const sizes = '(max-width: 860px) 210px, 270px';
	const where = $derived(data.city ? ` di ${data.city}` : '');
</script>

<Seo
	title="Golan Event: tiket acara tanpa drama"
	description="Cari konser, workshop, dan festival. Antre adil, bayar QRIS, tiket langsung di ponsel dengan QR yang berganti tiap 30 detik."
	image={heroPhoto}
	jsonLd={[faqJsonLd()]}
/>
<svelte:head>
	<!-- the biggest picture above the fold: start it before the CSS has finished -->
	<link rel="preload" as="image" href={collage.konser.src} imagesrcset={collage.konser.srcset} imagesizes={sizes} fetchpriority="high" />
</svelte:head>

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
	<!-- decorative: the photos carry no information the headline does not -->
	<div class="col" aria-hidden="true">
		<div class="pol p1 drift" style="--dy:-26px"><img src={collage.festival.src} srcset={collage.festival.srcset} {sizes} alt="" width="720" height="480" /><span class="hand cap">akhir tahun wajib</span></div>
		<div class="pol p2 drift" style="--dy:-60px"><img src={collage.konser.src} srcset={collage.konser.srcset} {sizes} alt="" width="720" height="480" fetchpriority="high" /><span class="hand cap">teriak sampai serak</span></div>
		<div class="pol p3 drift" style="--dy:-14px"><img src={collage.jazz.src} srcset={collage.jazz.srcset} {sizes} alt="" width="720" height="480" loading="lazy" /><span class="hand cap">healing sore</span></div>
		<span class="stk s1 float">Tiket aman, anti calo</span>
		<span class="stk s2 float">Bayar pakai QRIS</span>
		<span class="stk s3 float"><Logo size={52} word={false} /></span>
	</div>
</section>

<nav class="cats" aria-label="Kategori">
	{#each cats as c, i}
		<a class="cat" href="/cari?kategori={encodeURIComponent(c.name)}" use:reveal={{ delay: i * 70 }}>
			<span class="ci"><Icon name={c.icon} size={22} /></span>{c.name}
		</a>
	{/each}
</nav>

{#if stats.length}
	<ul class="stats" aria-label="Golan Event dalam angka" use:reveal>
		{#each stats as s}
			<li><strong class="display"><span use:countup={s.n}>{s.n.toLocaleString('id-ID')}</span>{s.plus ? '+' : ''}</strong><span>{s.label}</span></li>
		{/each}
	</ul>
{/if}

{#if data.forYou}
	{#await data.forYou then fy}
		{#if fy.hits.length}
			<section aria-labelledby="untukmu" class="sec">
				<div class="hd"><h2 id="untukmu" class="hl" use:reveal>Untukmu</h2><span class="hand note" aria-hidden="true">mirip yang pernah kamu ikuti</span></div>
				<div class="grid">
					{#each fy.hits.slice(0, fy.hits.length > 3 ? Math.floor(fy.hits.length / 3) * 3 : 3) as h, i (h.id)}
						<div use:reveal={{ delay: i * 80 }}><EventCard event={h} cover={fy.covers[h.coverMediaId]?.card} /></div>
					{/each}
				</div>
			</section>
		{/if}
	{/await}
{/if}

<section class="sec" aria-labelledby="semua">
	<div class="hd"><h2 id="semua" class="hl" use:reveal>Acara terbaru{where}</h2></div>
	{#if data.cities.length > 1 || data.city}
		<nav class="cities" aria-label="Filter kota">
			<a class="chip" href="/" aria-current={data.city ? undefined : 'true'}>Semua kota</a>
			{#each data.cities as c (c)}
				<a class="chip" href="/?kota={encodeURIComponent(c)}" aria-current={data.city === c ? 'true' : undefined}>{c}</a>
			{/each}
		</nav>
	{/if}
	{#if data.events.length}
		<div class="grid">
			{#each data.events.slice(0, data.events.length > 3 ? Math.floor(data.events.length / 3) * 3 : 3) as ev, i (ev.id)}
				<div use:reveal={{ delay: (i % 4) * 80 }}><EventCard event={ev} cover={data.covers[ev.coverMediaId]?.card} status={data.statuses[ev.id]} /></div>
			{/each}
		</div>
		{#if data.next}
			<p class="more"><a class="btn soft" href="?{new URLSearchParams({ ...(data.city ? { kota: data.city } : {}), halaman: data.next })}">Lihat lebih banyak <Icon name="arrow-right" size={18} /></a></p>
		{/if}
	{:else}
		<div class="empty" use:reveal>
			<svg viewBox="0 0 160 120" width="160" height="120" aria-hidden="true">
				<rect x="22" y="22" width="76" height="82" rx="4" fill="var(--color-surface)" stroke="var(--color-text)" stroke-width="3" transform="rotate(-7 60 63)" />
				<rect x="31" y="32" width="58" height="42" fill="var(--kuning)" transform="rotate(-7 60 63)" />
				<rect x="64" y="14" width="76" height="82" rx="4" fill="var(--color-surface)" stroke="var(--color-text)" stroke-width="3" transform="rotate(6 102 55)" />
				<rect x="73" y="24" width="58" height="42" fill="var(--merah-muda)" transform="rotate(6 102 55)" />
				<circle cx="124" cy="96" r="14" fill="var(--biru)" /><path d="M118 96h12M124 90v12" stroke="#fff" stroke-width="3" stroke-linecap="round" />
			</svg>
			<h3 class="display">{data.city ? `Belum ada acara di ${data.city}` : 'Belum ada acara yang tayang'}</h3>
			<p>
				{#if data.city}Acara di kota ini belum ada, tapi mungkin ada di kota lain. {:else}Acara muncul di sini begitu penyelenggara menayangkannya. {/if}Punya acara sendiri? Kamu bisa jadi yang pertama.
			</p>
			<div class="row act">
				<a class="btn sun" href="/penyelenggara"><Icon name="plus" size={18} />Jadi penyelenggara pertama</a>
				{#if data.city}<a class="btn ghost" href="/">Lihat semua kota</a>{/if}
			</div>
		</div>
	{/if}
</section>

{#if data.orgs.length}
	<section class="sec orgs" aria-labelledby="penyelenggara" use:reveal>
		<h2 id="penyelenggara" class="small">Penyelenggara acara di sini</h2>
		<ul>
			{#each data.orgs as o (o.id)}
				<li><a href="/o/{o.id}">
					{#if o.logo}<img src={o.logo} alt="" width="36" height="36" loading="lazy" />{:else}<span class="ini" aria-hidden="true">{initials(o.name)}</span>{/if}
					{o.name}
				</a></li>
			{/each}
		</ul>
	</section>
{/if}

{#if data.partners.length}
	<section class="sec partners" aria-labelledby="mitra" use:reveal>
		<h2 id="mitra" class="small">Bekerja sama langsung dengan kami</h2>
		<div class="marquee" style:--n={loop.length} role="group" aria-label="Logo mitra">
			{#each [0, 1] as copy}
				<ul class="track" aria-hidden={copy ? 'true' : undefined}>
					{#each loop as p, i (`${copy}-${i}`)}
						<li>
							{#if p.url}<a href={p.url} target="_blank" rel="noopener noreferrer" tabindex={copy ? -1 : undefined} aria-label="{p.name} (situs web, tab baru)"><img src={p.logo} alt={copy ? '' : p.name} loading="lazy" /></a>
							{:else}<img src={p.logo} alt={copy ? '' : p.name} loading="lazy" />{/if}
						</li>
					{/each}
				</ul>
			{/each}
		</div>
	</section>
{/if}

<section class="sec" aria-labelledby="cara">
	<div class="hd"><h2 id="cara" class="hl" use:reveal>Tiga langkah, tanpa drama</h2></div>
	<ol class="notes">
		{#each notes as s, i}
			<li class="sticky {s.c}" use:reveal={{ delay: i * 110 }}>
				<span class="hand n">{s.n}</span>
				<h3 class="display">{s.t}</h3>
				<p>{s.d}</p>
				<span class="hand val">{s.live}</span>
				<span class="eg">Contoh tampilan</span>
			</li>
		{/each}
	</ol>
</section>

<section class="sec" aria-labelledby="aman">
	<div class="hd"><h2 id="aman" class="hl" use:reveal>Kenapa aman</h2></div>
	<ul class="safe">
		{#each safe as s, i}
			<li use:reveal={{ delay: i * 90 }}>
				<span class="si"><Icon name={s.icon} size={24} /></span>
				<h3 class="display">{s.t}</h3>
				<p>{s.d}</p>
			</li>
		{/each}
	</ul>
</section>

{#if data.testimonials.length}
	<section class="sec" aria-labelledby="kata">
		<div class="hd"><h2 id="kata" class="hl" use:reveal>Kata mereka</h2></div>
		<ul class="quotes">
			{#each data.testimonials as t}
				<li use:reveal><blockquote>{t.quote}</blockquote><p><strong>{t.name}</strong>, {t.role}</p></li>
			{/each}
		</ul>
	</section>
{/if}

<section class="sec org" aria-labelledby="jual" use:reveal>
	<span class="stk s4 float">Untuk penyelenggara</span>
	<div>
		<h2 id="jual" class="hl">Punya acara? Jual tiketnya di sini.</h2>
		<p class="lede">Buka halaman acara, atur tiket dan harga, lalu tayangkan.</p>
		<div class="row">
			<a class="btn sun big" href="/penyelenggara">Mulai jual tiket</a>
			<a class="btn ghost big onink" href="/bantuan">Lihat cara kerja</a>
		</div>
		<ol class="steps">
			{#each steps as s, i}
				<li><span class="num" aria-hidden="true">{i + 1}</span><div><strong>{s.t}</strong><span>{s.d}</span></div></li>
			{/each}
		</ol>
	</div>
	<div class="money">
		{#if data.fees && ex}
			<h3 class="display">Biaya dan pencairan</h3>
			<p>Biaya layanan <strong>{pct(data.fees.bps)}%</strong> ditambah <strong>{formatRupiah(data.fees.flat)}</strong> per tiket.{#if data.fees.payoutDay} Dana dicairkan tiap tanggal <strong>{data.fees.payoutDay}</strong>{#if data.fees.holdDays}, {data.fees.holdDays} hari setelah acara selesai{/if}.{/if}</p>
			<dl class="calc" aria-label="Contoh hitungan">
				<div><dt>{ex.qty} tiket × {formatRupiah(ex.price)}</dt><dd>{formatRupiah(ex.gross)}</dd></div>
				<div><dt>Biaya layanan</dt><dd>− {formatRupiah(ex.fee)}</dd></div>
				<div class="total"><dt>Yang kamu terima</dt><dd>{formatRupiah(ex.net)}</dd></div>
			</dl>
			<p class="eg2">Contoh hitungan, angka penjualan hanya ilustrasi.</p>
		{/if}
		<dl class="perks">
			{#each perks as p}<div><dt>{p.t}</dt><dd>{p.d}</dd></div>{/each}
		</dl>
	</div>
</section>

<section class="sec faq" aria-labelledby="faq">
	<h2 id="faq" class="hl" use:reveal>Yang sering ditanyakan</h2>
	<div class="qa" use:reveal={{ delay: 100 }}>
		{#each faq as [q, a], i}
			<Disclosure open={i === 0} title={q}><p>{a}</p></Disclosure>
		{/each}
		<p class="more-help">Belum terjawab? <a href="/bantuan">Buka halaman Bantuan</a>.</p>
	</div>
</section>

<section class="end" use:reveal>
	<div class="art spin-on-scroll" aria-hidden="true"><Logo size={250} word={false} /></div>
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
		/* scale only: the photo is the page's biggest image and must never wait on a fade to be painted */
		animation: golan-drop 0.9s var(--ease-out) both; animation-delay: var(--d, 0ms);
	}
	.pol::before { content: ''; position: absolute; top: -13px; left: 50%; width: 82px; height: 26px; margin-left: -41px; background: rgb(245 183 0 / 0.78); rotate: -3deg; }
	.pol img { width: 100%; height: auto; aspect-ratio: 1 / 0.9; object-fit: cover; }
	.cap { display: block; text-align: center; font-size: 1.7rem; padding-top: 8px; }
	.p1 { width: 250px; left: 0; top: 24px; rotate: -6deg; --d: 100ms; }
	.p2 { width: 270px; right: 0; top: 0; rotate: 5deg; --d: 180ms; }
	.p3 { width: 250px; left: 150px; bottom: 0; rotate: -2deg; --d: 260ms; }
	.col:hover .pol { rotate: 0deg; }
	.stk {
		position: absolute; z-index: 1; display: grid; place-items: center; text-align: center; font-weight: var(--weight-extrabold); line-height: 1.05;
		border: 3px solid var(--color-surface); box-shadow: 0 8px 14px -8px rgb(14 19 48 / 0.5); color: var(--tinta);
		animation: golan-pop-in 0.6s var(--ease-out) both, golan-bob 5s ease-in-out 1.4s infinite alternate; animation-delay: 700ms, 1.4s;
	}
	.s1 { width: 124px; height: 124px; border-radius: 50%; background: var(--merah-muda); right: 0; bottom: 64px; rotate: 10deg; padding: 12px; font-size: 1.05rem; }
	.s2 { padding: 10px 18px; border-radius: var(--radius-pill); background: var(--kuning); left: 0; bottom: 118px; rotate: -8deg; }
	.s3 { width: 80px; height: 80px; border-radius: 50%; background: #fff; right: 150px; top: -22px; rotate: -12deg; }
	@keyframes golan-drop { from { scale: 0.92; } to { scale: 1; } }
	@keyframes golan-pop-in { from { opacity: 0; scale: 0.4; } to { opacity: 1; scale: 1; } }
	@keyframes golan-bob { to { transform: translateY(-8px); } }
	/* the collage drifts at three speeds as the page scrolls (compositor-only: translate) */
	@supports (animation-timeline: scroll()) {
		.drift { animation: golan-drop 0.9s var(--ease-out) var(--d, 0ms) both, golan-drift linear both; animation-timeline: auto, scroll(root); animation-range: normal, 0 80vh; }
		@keyframes golan-drift { to { translate: 0 var(--dy); } }
	}
	/* ---- categories ---- */
	.cats { display: flex; flex-wrap: wrap; gap: var(--space-3); margin-bottom: var(--space-8); }
	.cats > .cat { flex: 1 1 200px; }
	.cat { display: flex; align-items: center; gap: var(--space-3); padding: var(--space-3) var(--space-4); border-radius: var(--radius-pill); background: var(--color-surface); border: 2px solid var(--color-text); color: var(--color-text); font-weight: var(--weight-bold); text-decoration: none; transition: transform var(--duration-base) var(--ease-out), box-shadow var(--duration-base) var(--ease-out); }
	.cat:hover { transform: translateY(-3px) rotate(-1deg); box-shadow: 0 6px 0 -2px var(--color-text); }
	.cat:hover .ci { animation: golan-wiggle 0.5s var(--ease-out); }
	@keyframes golan-wiggle { 30% { rotate: -14deg; scale: 1.12; } 60% { rotate: 10deg; } }
	.ci { width: 40px; height: 40px; border-radius: 50%; display: grid; place-items: center; background: var(--kuning); color: var(--tinta); flex: none; }
	.cat:nth-child(2) .ci { background: var(--merah-muda); }
	.cat:nth-child(3) .ci { background: var(--oranye); }
	.cat:nth-child(4) .ci { background: var(--biru); color: #fff; }
	/* ---- stats ---- */
	.stats { list-style: none; margin: var(--space-12) 0 0; padding: var(--space-6) var(--space-4); display: flex; flex-wrap: wrap; justify-content: space-around; gap: var(--space-6); background: var(--color-surface); border: 2px dashed var(--color-text); border-radius: 28px; }
	.stats li { display: grid; text-align: center; color: var(--color-text-muted); }
	.stats strong { font-size: clamp(2.4rem, 5vw, 3.6rem); line-height: 1; color: var(--color-text); }
	/* ---- sections ---- */
	.sec { margin-block: var(--space-16); }
	.hd { display: flex; align-items: end; justify-content: space-between; gap: var(--space-4); margin-bottom: var(--space-6); }
	.hd h2 { margin: 0; }
	.note { font-size: 1.9rem; color: var(--color-link); rotate: -3deg; white-space: nowrap; }
	.more { text-align: center; margin-top: var(--space-8); }
	.cities { display: flex; flex-wrap: wrap; gap: var(--space-2); margin-bottom: var(--space-8); }
	.chip { display: inline-flex; align-items: center; min-height: 44px; padding: 0 var(--space-4); border-radius: var(--radius-pill); border: 2px solid var(--color-text); background: var(--color-surface); color: var(--color-text); font-weight: var(--weight-bold); text-decoration: none; transition: translate var(--duration-base) var(--ease-out), background var(--duration-fast); }
	.chip:hover { translate: 0 -2px; }
	.chip[aria-current='true'] { background: var(--tinta); color: #fff; }
	:global(:root[data-theme='dark']) .chip[aria-current='true'] { background: var(--kuning); color: var(--tinta); }
	.empty { display: grid; justify-items: center; gap: var(--space-3); padding: var(--space-12) var(--space-4); text-align: center; background: var(--color-surface); border: 2px dashed var(--color-text); border-radius: 28px; }
	.empty h3 { font-size: 1.8rem; margin: 0; }
	.empty p { max-width: 44ch; color: var(--color-text-muted); margin: 0; }
	.act { justify-content: center; margin-top: var(--space-3); }
	.partners { display: grid; gap: var(--space-4); }
	.partners .small { font-size: var(--text-base); color: var(--color-text-muted); margin: 0; }
	/* Two identical tracks side by side; sliding by one track's width loops without a seam. */
	.marquee { display: flex; overflow: hidden; mask-image: linear-gradient(90deg, transparent, #000 8%, #000 92%, transparent); }
	.track { flex: none; display: flex; align-items: center; gap: var(--space-12); margin: 0; list-style: none; padding: 0 1.5rem; animation: marquee calc(var(--n) * 4s) linear infinite; }
	.marquee:hover .track, .marquee:focus-within .track { animation-play-state: paused; }
	.partners li { flex: none; display: grid; place-items: center; }
	.partners li a { display: grid; place-items: center; width: 100%; height: 100%; }
	.partners img { height: 64px; width: auto; max-width: 200px; object-fit: contain; }
	@keyframes marquee { to { transform: translateX(-100%); } }
	/* Without motion it is a row to scroll by hand; the second copy is only for the loop. */
	@media (prefers-reduced-motion: reduce) { .marquee { overflow-x: auto; mask-image: none; } .track { animation: none; } .track[aria-hidden='true'] { display: none; } }
	.orgs { display: grid; gap: var(--space-3); }
	.orgs .small { font-size: var(--text-base); color: var(--color-text-muted); margin: 0; }
	.orgs ul { list-style: none; display: flex; flex-wrap: wrap; gap: var(--space-3); margin: 0; padding: 0; }
	.orgs a { display: inline-flex; align-items: center; gap: var(--space-2); min-height: 44px; padding: 4px var(--space-4) 4px 4px; border-radius: var(--radius-pill); background: var(--color-surface); border: 2px solid var(--color-text); color: var(--color-text); font-weight: var(--weight-bold); text-decoration: none; }
	.orgs img, .ini { width: 36px; height: 36px; border-radius: 50%; object-fit: cover; }
	.ini { display: grid; place-items: center; background: var(--kuning); color: var(--tinta); font-size: var(--text-xs); font-weight: var(--weight-extrabold); }
	/* ---- sticky notes (rotate is its own property, so the reveal's transform never fights it) ---- */
	.notes { list-style: none; margin: 0; padding: var(--space-2) 0 0; display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: var(--space-8); }
	.sticky { position: relative; padding: 36px 28px 28px; min-height: 320px; color: var(--tinta); box-shadow: 0 18px 26px -20px rgb(14 19 48 / 0.7); transition: rotate 0.5s var(--ease-out), translate 0.5s var(--ease-out); }
	.sticky:hover { rotate: 0deg !important; translate: 0 -8px; }
	.sticky::before { content: ''; position: absolute; top: -12px; left: 50%; width: 76px; height: 26px; margin-left: -38px; background: rgb(255 255 255 / 0.6); rotate: 2deg; }
	.sticky:nth-child(1) { rotate: -2deg; } .sticky:nth-child(2) { rotate: 1.5deg; } .sticky:nth-child(3) { rotate: -1deg; }
	.sticky.sun { background: var(--kuning); } .sticky.pink { background: var(--merah-muda); } .sticky.biru { background: var(--biru); color: #fff; }
	.sticky .n { font-size: 1.7rem; opacity: 0.8; }
	.sticky h3 { font-size: 2.7rem; margin: 4px 0 8px; line-height: 1; }
	.sticky p { max-width: 26ch; }
	.sticky .val { font-size: 2.3rem; display: block; margin-top: var(--space-4); }
	.eg { display: inline-block; margin-top: var(--space-1); padding: 2px 10px; border-radius: var(--radius-pill); border: 1.5px dashed currentColor; font-size: var(--text-xs); font-weight: var(--weight-bold); }
	/* ---- why it is safe ---- */
	.safe { list-style: none; margin: 0; padding: 0; display: grid; grid-template-columns: repeat(4, minmax(0, 1fr)); gap: var(--space-6); }
	.safe li { background: var(--color-surface); border: 2px solid var(--color-text); border-radius: 24px; padding: var(--space-6) var(--space-4); transition: translate var(--duration-base) var(--ease-out), box-shadow var(--duration-base) var(--ease-out); }
	.safe li:hover { translate: 0 -6px; box-shadow: 0 10px 0 -4px var(--color-text); }
	.si { width: 52px; height: 52px; border-radius: 50%; display: grid; place-items: center; background: var(--kuning); color: var(--tinta); margin-bottom: var(--space-3); }
	.safe li:nth-child(2) .si { background: var(--merah-muda); } .safe li:nth-child(3) .si { background: var(--oranye); } .safe li:nth-child(4) .si { background: var(--biru); color: #fff; }
	.safe h3 { font-size: 1.3rem; margin-bottom: var(--space-2); }
	.safe p { color: var(--color-text-muted); margin: 0; }
	.quotes { list-style: none; margin: 0; padding: 0; display: grid; grid-template-columns: repeat(auto-fit, minmax(16rem, 1fr)); gap: var(--space-6); }
	.quotes li { background: var(--color-surface); border: 2px solid var(--color-text); border-radius: 24px; padding: var(--space-6); }
	.quotes blockquote { margin: 0 0 var(--space-3); font-size: var(--text-lg); }
	/* ---- organizer ---- */
	.org { position: relative; display: grid; grid-template-columns: minmax(0, 1fr) minmax(0, 1fr); gap: var(--space-12); background: var(--tinta); color: #fff; border-radius: 32px; padding: clamp(var(--space-6), 5vw, var(--space-16)); }
	.org h2, .org h3 { color: #fff; }
	.lede { font-size: var(--text-lg); max-width: 26ch; margin: var(--space-4) 0 var(--space-6); opacity: 0.9; }
	.org .btn.ghost { color: #fff; border-color: rgb(255 255 255 / 0.5); }
	.steps { list-style: none; margin: var(--space-8) 0 0; padding: 0; display: grid; gap: var(--space-4); }
	.steps li { display: flex; gap: var(--space-3); align-items: start; }
	.steps div { display: grid; }
	.steps span:not(.num) { opacity: 0.8; }
	.num { flex: none; width: 36px; height: 36px; border-radius: 50%; display: grid; place-items: center; background: var(--kuning); color: var(--tinta); font-weight: var(--weight-extrabold); }
	.money { display: grid; gap: var(--space-4); align-content: start; }
	.money h3 { font-size: 1.6rem; margin: 0; }
	.money p { margin: 0; opacity: 0.9; max-width: 44ch; }
	.calc { margin: 0; padding: var(--space-4); border-radius: 20px; background: rgb(255 255 255 / 0.08); border: 1.5px dashed rgb(255 255 255 / 0.4); display: grid; gap: var(--space-2); }
	.calc div { display: flex; justify-content: space-between; gap: var(--space-4); }
	.calc dt { opacity: 0.85; }
	.calc dd { margin: 0; font-weight: var(--weight-extrabold); white-space: nowrap; }
	.calc .total { border-top: 1.5px solid rgb(255 255 255 / 0.35); padding-top: var(--space-2); font-size: var(--text-lg); color: var(--kuning); }
	.calc .total dt { opacity: 1; }
	.money .eg2 { font-size: var(--text-xs); opacity: 0.7; }
	.perks { display: grid; gap: var(--space-3); margin: var(--space-2) 0 0; }
	.perks dt { font-family: var(--font-display); font-weight: var(--weight-extrabold); font-size: 1.1rem; letter-spacing: -0.02em; }
	.perks dd { margin: 0; opacity: 0.8; max-width: 38ch; }
	.s4 { right: 36px; top: -20px; padding: 9px 18px; border-radius: var(--radius-pill); background: var(--merah-muda); rotate: 5deg; border-color: var(--color-bg); }
	/* ---- FAQ ---- */
	.faq { display: grid; grid-template-columns: minmax(0, 0.8fr) minmax(0, 1.2fr); gap: var(--space-12); align-items: start; }
	.qa :global(.ds) { border-top: 2px solid var(--color-text); padding: var(--space-2) 0; }
	.qa :global(.ds:last-of-type) { border-bottom: 2px solid var(--color-text); }
	.qa :global(.hd) { font-size: var(--text-lg); }
	.qa :global(.in p) { margin: var(--space-2) 0 0; color: var(--color-text-muted); max-width: 56ch; }
	.more-help { margin-top: var(--space-4); }
	/* ---- closing ---- */
	.end { position: relative; overflow: hidden; margin-block: var(--space-16) 0; padding: clamp(var(--space-8), 6vw, 5.5rem); background: var(--merah-muda); color: var(--tinta); border: 3px solid var(--tinta); border-radius: 36px; }
	.end h2 { font-size: clamp(2.8rem, 7.4vw, 6.4rem); max-width: 12ch; margin-bottom: var(--space-6); }
	.end .search { border-color: var(--tinta); position: relative; }
	/* the full-colour mark on a white sticker, so it keeps its colours on the pink */
	.art { position: absolute; right: -50px; bottom: -60px; width: 340px; height: 340px; display: grid; place-items: center; border-radius: 50%; background: var(--color-bg); border: 3px solid var(--color-text); color: var(--color-text); pointer-events: none;  }
	@media (max-width: 960px) { .safe { grid-template-columns: repeat(2, minmax(0, 1fr)); } }
	@media (max-width: 860px) {
		.hero, .org, .faq, .notes { grid-template-columns: minmax(0, 1fr); }
		.col { height: 500px; }
		.p1 { width: 190px; } .p2 { width: 210px; } .p3 { width: 190px; left: 100px; }
		.s3 { right: 90px; }
		.hd { flex-direction: column; align-items: start; gap: var(--space-2); }
	}
	@media (max-width: 560px) { .safe { grid-template-columns: minmax(0, 1fr); } }
	@media (prefers-reduced-motion: reduce) { .stk, .float { animation: none; translate: none; } }
</style>
