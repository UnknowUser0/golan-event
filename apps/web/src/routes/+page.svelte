<script lang="ts">
	import EventCard from '@golan/ui/EventCard.svelte';
	import Icon from '@golan/ui/Icon.svelte';
	import Words from '@golan/ui/Words.svelte';
	import { reveal } from '@golan/ui/motion';
	import { burst3d, heroPhoto } from '@golan/ui/images';
	let { data } = $props();
	const cats = [
		{ name: 'Musik', icon: 'music' },
		{ name: 'Seminar', icon: 'mic' },
		{ name: 'Kuliner', icon: 'coffee' },
		{ name: 'Festival', icon: 'star' }
	];
	const steps = [
		{ icon: 'users', t: 'Antre yang adil', d: 'Acara ramai diundi urutannya. Tidak perlu berebut detik pertama.' },
		{ icon: 'qr', t: 'Bayar dengan QRIS', d: 'Satu kode, aplikasi bank atau e-wallet apa pun. Status berubah sendiri.' },
		{ icon: 'ticket', t: 'Tiket di ponsel', d: 'QR berganti tiap 30 detik, jadi tangkapan layar tidak bisa dipakai.' }
	];
</script>

<svelte:head><title>Golan Event — Temukan acara seru</title></svelte:head>

<section class="hero-block hero">
	<img class="photo" src={heroPhoto} alt="" width="1600" height="900" fetchpriority="high" />
	<div class="shade" aria-hidden="true"></div>
	<img class="art parallax" src={burst3d} alt="" width="900" height="900" />
	<div class="copy">
		<p class="chip kicker enter"><Icon name="zap" size={14} /> Tiket acara tanpa drama</p>
		<h1><Words text="Temukan acara seru di dekatmu" /></h1>
		<p class="lead enter" style="--d:500ms">Konser, workshop, festival. Antre adil, bayar QRIS, tiket langsung di ponsel.</p>
		<form class="search enter" style="--d:650ms" method="GET" action="/cari" role="search">
			<label class="sr-only" for="q">Cari acara</label>
			<Icon name="search" size={20} />
			<input id="q" name="q" type="search" placeholder="Konser, workshop, atau kota" maxlength="200" autocomplete="off" />
			<button class="btn sun">Cari</button>
		</form>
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
				<h2 id="untukmu">Untukmu</h2>
				<p class="muted">Mirip acara yang pernah kamu ikuti.</p>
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
	<h2 id="semua" use:reveal>Acara terbaru{data.city ? ` di ${data.city}` : ''}</h2>
	{#if data.events.length}
		<div class="grid">
			{#each data.events as ev, i (ev.id)}
				<div use:reveal={{ delay: (i % 3) * 80 }}><EventCard event={ev} cover={data.covers[ev.coverMediaId]?.card} /></div>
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
	<h2 id="cara" use:reveal>Cara kerjanya</h2>
	<ol class="steps">
		{#each steps as s, i}
			<li class="card step" use:reveal={{ delay: i * 100 }}>
				<span class="num display">{i + 1}</span>
				<span class="si"><Icon name={s.icon} size={26} /></span>
				<h3>{s.t}</h3>
				<p class="muted">{s.d}</p>
			</li>
		{/each}
	</ol>
</section>

<section class="hero-block cta" use:reveal>
	<img class="art slow-spin" src={burst3d} alt="" width="900" height="900" loading="lazy" />
	<div class="copy2">
		<h2 class="display">Punya acara? Jual tiketnya di sini.</h2>
		<p class="muted">Dasbor penjualan langsung, check-in dengan pemindai, dan pencairan yang jelas.</p>
		<a class="btn pink big" href="/penyelenggara">Mulai jadi penyelenggara <Icon name="arrow-right" size={20} /></a>
	</div>
</section>

<style>
	.hero { margin-block: var(--space-4) var(--space-6); min-height: clamp(380px, 62vh, 560px); display: flex; align-items: flex-end; padding: 0; isolation: isolate; }
	.photo { position: absolute; inset: 0; width: 100%; height: 100%; object-fit: cover; z-index: -2; }
	.shade { position: absolute; inset: 0; z-index: -1; background: linear-gradient(90deg, rgb(14 19 48 / 0.94) 8%, rgb(14 19 48 / 0.55) 55%, rgb(14 19 48 / 0.2)), linear-gradient(0deg, rgb(14 19 48 / 0.7), transparent 55%); }
	.art { position: absolute; right: -6%; top: 50%; margin-top: -26%; width: min(52%, 520px); z-index: -1; pointer-events: none; filter: drop-shadow(0 30px 40px rgb(0 0 0 / 0.35)); }
	.copy { padding: var(--space-12) var(--space-6) var(--space-8); max-width: 40rem; }
	.kicker { background: var(--kuning); color: var(--tinta); border: 0; margin-bottom: var(--space-4); }
	.hero h1 { color: #fff; font-size: clamp(2rem, 6vw, 3.75rem); line-height: 1.02; max-width: 16ch; margin-bottom: var(--space-4); }
	.lead { color: #d5d9f0; max-width: 34rem; font-size: var(--text-lg); }
	.search { display: flex; align-items: center; gap: var(--space-2); background: var(--color-surface); color: var(--color-text-muted); border-radius: var(--radius-pill); padding: 6px 6px 6px var(--space-4); max-width: 34rem; margin-top: var(--space-6); box-shadow: 0 18px 40px rgb(0 0 0 / 0.3); }
	.search input { border: 0; background: transparent; box-shadow: none !important; min-height: 44px; padding-inline: var(--space-2); }
	.search .btn { flex: none; }
	.cats { display: grid; grid-template-columns: repeat(4, 1fr); gap: var(--space-3); margin-bottom: var(--space-8); }
	.cat { display: flex; align-items: center; gap: var(--space-3); padding: var(--space-3) var(--space-4); border-radius: var(--radius-pill); background: var(--color-surface); border: 1px solid var(--color-border); color: var(--color-text); font-weight: var(--weight-bold); text-decoration: none; transition: transform var(--duration-base) var(--ease-out), box-shadow var(--duration-base); }
	.cat:hover { transform: translateY(-3px); box-shadow: var(--shadow-card); }
	.ci { width: 40px; height: 40px; border-radius: 50%; display: grid; place-items: center; background: var(--kuning); color: var(--tinta); flex: none; }
	.cat:nth-child(2) .ci { background: var(--merah-muda); }
	.cat:nth-child(3) .ci { background: var(--oranye); }
	.cat:nth-child(4) .ci { background: var(--biru); color: #fff; }
	.sec { margin-block: var(--space-12); }
	.more { text-align: center; margin-top: var(--space-6); }
	.empty { display: grid; place-items: center; gap: var(--space-3); padding: var(--space-12); text-align: center; color: var(--color-text-muted); }
	.steps { list-style: none; margin: 0; padding: 0; display: grid; gap: var(--space-4); grid-template-columns: repeat(auto-fit, minmax(240px, 1fr)); }
	.step { position: relative; overflow: hidden; }
	.num { position: absolute; right: var(--space-4); top: var(--space-2); font-size: 4.5rem; opacity: 0.08; line-height: 1; }
	.si { width: 52px; height: 52px; border-radius: 50%; display: grid; place-items: center; background: var(--color-primary-soft); color: var(--color-on-primary-soft); margin-bottom: var(--space-4); }
	.cta { display: flex; align-items: center; min-height: 280px; padding: var(--space-8) var(--space-6); isolation: isolate; }
	.cta .art { right: -80px; top: -60px; margin: 0; width: 380px; opacity: 0.9; z-index: 0; }
	.copy2 { position: relative; max-width: 30rem; }
	.copy2 h2 { color: #fff; font-size: clamp(1.6rem, 4vw, 2.4rem); }
	@media (max-width: 720px) {
		.cats { grid-template-columns: repeat(2, 1fr); }
		.art { opacity: 0.55; width: 80%; right: -25%; }
		.cta .art { opacity: 0.35; }
		.search .btn { padding-inline: var(--space-4); }
	}
</style>
