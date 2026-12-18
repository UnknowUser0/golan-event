<script lang="ts">
	import Pager from '@golan/ui/Pager.svelte';
	import { confirmDialog } from '@golan/ui/confirm';
	import NumberField from '@golan/ui/NumberField.svelte';
	import DateTime from '@golan/ui/DateTime.svelte';
	import Select from '@golan/ui/Select.svelte';
	import Check from '@golan/ui/Check.svelte';
	import Icon from '@golan/ui/Icon.svelte';
	import Metric from '@golan/ui/Metric.svelte';
	import { portal } from '@golan/ui/floating';
	import OrgPicker, { type Pick } from '#lib/components/OrgPicker.svelte';
	import { enhance } from '$app/forms';
	import { batchLabel } from '#lib/admin.ts';
	import { formatRupiah, formatShort } from '@golan/ui/format';
	import type { PayoutPolicy } from '@golan/ui/types';
	let { data } = $props();
	const tzLabel = (z: string) => data.timezones.find(([v]) => v === z)?.[1] ?? z;
	const name = (id: string) => data.names[id] ?? id.slice(0, 8);
	const sentence = (p: PayoutPolicy) => `tanggal ${p.payoutDayOfMonth}, batas ${p.cutoffTime} ${tzLabel(p.timezone)}, tahan ${p.holdDaysAfterEvent} hari, minimal ${formatRupiah(p.minWithdrawalAmount?.idr)}`;

	let tab = $state<'batch' | 'aturan'>('batch');
	// '' edits the default rule, 'new' adds an override, else an organization id.
	let editing = $state<string | null>(null);
	let picking = $state(false);
	let picked = $state<Pick | null>(null);
	let busy = $state(false);
	const policy = $derived(editing === '' ? data.def : data.overrides.find((o) => o.organizationId === editing));
	const close = () => { editing = null; picked = null; };
	const statusChips = $derived([{ v: '', l: 'Semua' }, ...data.statuses.map((s) => ({ v: s, l: batchLabel[s] }))]);
	const urgent = ['BATCH_STATUS_FAILED', 'BATCH_STATUS_SUBMIT_UNKNOWN', 'BATCH_STATUS_REJECTED'];
</script>

<svelte:head><title>Pencairan — Admin Golan Event</title></svelte:head>

<h1>Pencairan dana penyelenggara</h1>
<p class="muted">
	Dana tiket tertahan sampai acara selesai ditambah masa tahan, lalu bisa ditarik kapan saja dan ditransfer pada tanggal cair.
	Pengajuan ke Midtrans dan persetujuannya harus oleh dua admin berbeda.
</p>

<div class="metrics m3">
	<Metric icon="upload" label="Perlu diajukan" value={data.summary.toSubmit.count} hint={formatRupiah(data.summary.toSubmit.amount)} />
	<Metric icon="check" label="Menunggu persetujuan" value={data.summary.toApprove.count} hint={formatRupiah(data.summary.toApprove.amount)} />
	<Metric icon="wallet" label="Sedang diproses bank" value={data.summary.running.count} hint={formatRupiah(data.summary.running.amount)} />
</div>

<div class="tabs" role="tablist" aria-label="Bagian pencairan">
	<button role="tab" aria-selected={tab === 'batch'} class:on={tab === 'batch'} onclick={() => (tab = 'batch')}>Batch pencairan</button>
	<button role="tab" aria-selected={tab === 'aturan'} class:on={tab === 'aturan'} onclick={() => (tab = 'aturan')}>Aturan tanggal cair <span class="cnt">{data.overrides.length + 1}</span></button>
</div>

{#if tab === 'batch'}
	<nav class="chips" aria-label="Saring status">
		{#each statusChips as c (c.v)}
			<a href={c.v ? `?status=${c.v}` : '?'} class:on={(data.status ?? '') === c.v} aria-current={(data.status ?? '') === c.v ? 'true' : undefined}>{c.l}</a>
		{/each}
	</nav>

	<ul class="batches">
		{#each data.batches as b (b.id)}
			<li class="card batch" class:warn={urgent.includes(b.status)}>
				<div class="bh">
					<span class="lg">{#if data.logos[b.organizationId]}<img src={data.logos[b.organizationId]} alt="" />{:else}<Icon name="building" size={20} />{/if}</span>
					<div class="who">
						<strong>{name(b.organizationId)}</strong>
						<span class="muted">Periode {b.period} · {b.withdrawals ?? 0} penarikan · {formatShort(b.createdAt)}</span>
					</div>
					<span class="badge" class:good={b.status === 'BATCH_STATUS_COMPLETED'} class:urgent={urgent.includes(b.status)}>{batchLabel[b.status] ?? b.status}</span>
				</div>
				<div class="bm">
					<strong class="display amt">{formatRupiah(b.amount?.idr)}</strong>
					<span class="muted">{b.bankCode ? `${b.bankCode.toUpperCase()} ···${b.accountLast4}` : ''}{b.referenceNo ? ` · Ref ${b.referenceNo}` : ''}</span>
				</div>
				{#if b.error}<p class="err"><Icon name="alert" size={15} /> {b.error}</p>{/if}
				{#if ['BATCH_STATUS_PENDING_SUBMIT', 'BATCH_STATUS_AWAITING_APPROVAL', 'BATCH_STATUS_SUBMIT_UNKNOWN'].includes(b.status)}
					<div class="acts">
						{#if b.status === 'BATCH_STATUS_PENDING_SUBMIT'}
							<form method="POST" action="?/submit" use:enhance={async ({ cancel }) => { if (!(await confirmDialog(`Ajukan ${formatRupiah(b.amount?.idr)} ke Midtrans?`))) cancel(); }}>
								<input type="hidden" name="id" value={b.id} /><button class="btn">Ajukan ke Midtrans</button>
							</form>
						{:else if b.status === 'BATCH_STATUS_AWAITING_APPROVAL'}
							{#if b.makerId === data.meId}
								<p class="hint"><Icon name="lock" size={14} /> Anda yang mengajukan. Persetujuan harus oleh admin lain.</p>
							{:else}
								<form method="POST" action="?/approve" use:enhance={async ({ cancel }) => { if (!(await confirmDialog(`Setujui transfer ${formatRupiah(b.amount?.idr)}? Uang akan dikirim.`))) cancel(); }} class="row">
									<input type="hidden" name="id" value={b.id} />
									<label class="sr-only" for="otp-{b.id}">OTP</label>
									<input id="otp-{b.id}" name="otp" inputmode="numeric" data-filter="digits" maxlength="8" autocomplete="one-time-code" placeholder="OTP (jika diminta)" />
									<button class="btn">Setujui</button>
								</form>
							{/if}
						{:else}
							<form method="POST" action="?/resolve" use:enhance class="row">
								<input type="hidden" name="id" value={b.id} />
								<label class="sr-only" for="ref-{b.id}">Nomor referensi</label>
								<input id="ref-{b.id}" name="referenceNo" data-filter="id" maxlength="64" placeholder="Ref dari portal Midtrans (kosongkan jika tidak ada)" />
								<button class="btn soft">Selesaikan</button>
							</form>
						{/if}
						{#if b.status !== 'BATCH_STATUS_SUBMIT_UNKNOWN'}
							<form method="POST" action="?/reject" use:enhance class="row">
								<input type="hidden" name="id" value={b.id} />
								<label class="sr-only" for="why-{b.id}">Alasan</label>
								<input id="why-{b.id}" name="reason" maxlength="200" required placeholder="Alasan menolak" />
								<button class="btn danger">Tolak</button>
							</form>
						{/if}
					</div>
				{/if}
			</li>
		{:else}
			<li class="card empty"><Icon name="wallet" size={32} /><p class="muted">Tidak ada batch{data.status ? ' dengan status ini' : ''}.</p></li>
		{/each}
	</ul>
	<Pager next={data.next} nextHref={(t) => `?${new URLSearchParams({ status: data.status, page: t })}`} firstHref={data.page ? `?${new URLSearchParams({ status: data.status })}` : undefined} label="Halaman pencairan" />
{:else}
	<section class="card def">
		<div class="dh">
			<div>
				<h2>Aturan bawaan</h2>
				<p class="hint">Berlaku untuk semua penyelenggara tanpa aturan khusus. Libur nasional belum dihitung, hanya Sabtu dan Minggu.</p>
			</div>
			<button type="button" class="btn soft" onclick={() => (editing = '')}>Ubah</button>
		</div>
		{#if data.def}
			<dl class="facts">
				<div><dt>Tanggal cair</dt><dd>{data.def.payoutDayOfMonth}</dd></div>
				<div><dt>Batas pengajuan</dt><dd>{data.def.cutoffTime} <small>{tzLabel(data.def.timezone)}</small></dd></div>
				<div><dt>Masa tahan</dt><dd>{data.def.holdDaysAfterEvent} hari</dd></div>
				<div><dt>Minimal penarikan</dt><dd>{formatRupiah(data.def.minWithdrawalAmount?.idr)}</dd></div>
				<div><dt>Akhir pekan</dt><dd>{data.def.shiftToNextBusinessDay ? 'Geser ke hari kerja' : 'Tidak digeser'}</dd></div>
			</dl>
		{/if}
	</section>

	<div class="oh">
		<h2>Aturan khusus ({data.overrides.length})</h2>
		<button type="button" class="btn" onclick={() => (editing = 'new')}><Icon name="plus" size={18} /> Tambah aturan khusus</button>
	</div>
	{#if data.overrides.length}
		<ul class="orgs">
			{#each data.overrides as o (o.organizationId)}
				<li class="card org">
					<div class="bh">
						<span class="lg">{#if data.logos[o.organizationId!]}<img src={data.logos[o.organizationId!]} alt="" />{:else}<Icon name="building" size={20} />{/if}</span>
						<strong class="who">{name(o.organizationId!)}</strong>
					</div>
					<p class="muted sent">{sentence(o)}</p>
					<div class="acts">
						<button type="button" class="btn soft" onclick={() => (editing = o.organizationId!)}>Ubah</button>
						<form method="POST" action="?/deletePolicy" use:enhance={async ({ cancel }) => { if (!(await confirmDialog(`Kembalikan ${name(o.organizationId!)} ke aturan bawaan?`))) cancel(); }}>
							<input type="hidden" name="organizationId" value={o.organizationId} />
							<button class="btn ghost">Pakai aturan bawaan</button>
						</form>
					</div>
				</li>
			{/each}
		</ul>
	{:else}
		<div class="card empty"><Icon name="building" size={32} /><p class="muted">Belum ada. Semua penyelenggara memakai aturan bawaan.</p></div>
	{/if}
{/if}

{#if editing !== null}
	{@const isNew = editing === 'new'}
	{@const orgId = isNew ? (picked?.id ?? '') : editing}
	<div class="golan-modal" role="presentation" use:portal onkeydown={(e) => e.key === 'Escape' && !picking && close()} onpointerdown={(e) => e.target === e.currentTarget && close()}>
		<div class="golan-modal-box box" role="dialog" aria-modal="true" aria-label="Aturan pencairan">
			<div class="top">
				<h2>{isNew ? 'Tambah aturan khusus' : editing === '' ? 'Ubah aturan bawaan' : `Aturan ${name(editing)}`}</h2>
				<button type="button" class="x" aria-label="Tutup" onclick={close}><Icon name="x" size={18} /></button>
			</div>
			<form method="POST" action="?/setPolicy" class="policy"
				use:enhance={() => { busy = true; return async ({ result, update }) => { await update({ reset: false }); busy = false; if (result.type === 'success') close(); }; }}>
				{#if isNew}
					<div class="wide">
						<span class="lbl">Organisasi</span>
						<button type="button" class="chosen" onclick={() => (picking = true)}>
							{#if picked}
								<span class="lg">{#if picked.logo}<img src={picked.logo} alt="" />{:else}<Icon name="building" size={20} />{/if}</span>
								<span class="tx"><strong>{picked.name}</strong><small class="muted">/{picked.slug}{picked.city ? ` · ${picked.city}` : ''}</small></span>
								<span class="chg">Ganti</span>
							{:else}
								<span class="lg"><Icon name="building" size={20} /></span><span class="tx"><strong>Pilih organisasi</strong><small class="muted">Lihat semua organisasi lengkap dengan logo dan bannernya</small></span>
							{/if}
						</button>
					</div>
				{/if}
				{#if orgId}<input type="hidden" name="organizationId" value={orgId} />{/if}
				<div><label for="day">Tanggal cair</label><NumberField id="day" name="day" min={1} max={28} required value={String(policy?.payoutDayOfMonth ?? 5)} /></div>
				<div><label for="cut">Batas pengajuan</label><DateTime id="cut" name="cutoff" mode="time" required value={policy?.cutoffTime ?? '10:00'} /></div>
				<div>
					<label for="tz">Zona waktu</label>
					<Select id="tz" name="timezone" value={policy?.timezone ?? 'Asia/Jakarta'} options={data.timezones.map(([v, l]) => ({ value: v, label: l }))} />
				</div>
				<div><label for="hold">Masa tahan (hari)</label><NumberField id="hold" name="holdDays" min={0} max={365} required value={String(policy?.holdDaysAfterEvent ?? 7)} /></div>
				<div class="wide"><label for="min">Minimal penarikan (Rp)</label><NumberField id="min" name="minWithdrawal" money bare required max={9999999999} value={policy?.minWithdrawalAmount?.idr ?? '50000'} /></div>
				<div class="wide check"><Check name="shift" checked={policy?.shiftToNextBusinessDay ?? true}>Geser ke hari kerja berikutnya</Check></div>
				<div class="golan-modal-act wide">
					<button type="button" class="btn ghost" onclick={close}>Batal</button>
					<button class="btn" disabled={busy || (isNew && !picked)}>{busy ? 'Menyimpan…' : isNew ? 'Tambah' : 'Simpan'}</button>
				</div>
			</form>
		</div>
	</div>
{/if}
{#if picking}<OrgPicker exclude={data.overrides.map((o) => o.organizationId ?? '')} onCancel={() => (picking = false)} onPick={(o) => { picked = o; picking = false; }} />{/if}

<style>
	.tabs { display: flex; gap: var(--space-1); border-bottom: 2px solid var(--color-border); margin: var(--space-4) 0; overflow-x: auto; overflow-y: hidden; }
	.tabs button { padding: var(--space-2) var(--space-4); border: 0; border-bottom: 3px solid transparent; margin-bottom: -2px; background: none; color: var(--color-text-muted); font: inherit; font-weight: var(--weight-bold); cursor: pointer; white-space: nowrap; }
	.tabs button.on { color: var(--color-text); border-color: var(--color-text); }
	.cnt { display: inline-grid; place-items: center; min-width: 22px; height: 22px; padding: 0 6px; margin-left: 4px; border-radius: 999px; background: var(--color-primary-soft); color: var(--color-on-primary-soft); font-size: var(--text-xs); }
	.chips { display: flex; flex-wrap: wrap; gap: var(--space-2); margin-bottom: var(--space-3); }
	.chips a { padding: 4px 14px; border-radius: 999px; border: 2px solid var(--color-border); color: inherit; text-decoration: none; font-size: var(--text-sm); font-weight: var(--weight-bold); }
	.chips a.on { background: var(--color-text); border-color: var(--color-text); color: var(--color-bg); }
	.batches, .orgs { list-style: none; margin: 0 0 var(--space-3); padding: 0; display: grid; gap: var(--space-3); }
	.orgs { grid-template-columns: repeat(auto-fill, minmax(min(100%, 20rem), 1fr)); }
	.batch, .org { margin: 0; display: grid; gap: var(--space-2); }
	.batch.warn { border-color: var(--color-urgent-text); }
	.bh { display: flex; align-items: center; gap: var(--space-3); }
	.lg { flex: none; width: 44px; height: 44px; border-radius: 12px; display: grid; place-items: center; overflow: hidden; background: var(--color-primary-soft); color: var(--color-on-primary-soft); }
	.lg img { width: 100%; height: 100%; object-fit: cover; }
	.who { display: grid; flex: 1; min-width: 0; }
	.who > :global(*), strong.who { overflow-wrap: anywhere; }
	.bm { display: flex; flex-wrap: wrap; align-items: baseline; gap: var(--space-1) var(--space-3); }
	.amt { font-size: 1.75rem; line-height: 1.1; font-variant-numeric: tabular-nums; }
	.err { margin: 0; display: flex; gap: var(--space-2); color: var(--color-urgent-text); font-size: var(--text-sm); overflow-wrap: anywhere; }
	.acts { display: flex; flex-wrap: wrap; gap: var(--space-2) var(--space-4); border-top: 2px dashed var(--color-border); padding-top: var(--space-3); align-items: center; }
	.acts form.row { flex: 1 1 18rem; }
	.acts form.row input { flex: 1; min-width: 0; }
	.acts .hint { margin: 0; display: flex; align-items: center; gap: var(--space-1); }
	.sent { margin: 0; font-size: var(--text-sm); }
	.org .acts { border-top: 0; padding-top: 0; }
	.empty { display: grid; justify-items: center; gap: var(--space-2); padding: var(--space-8) var(--space-4); color: var(--color-text-muted); text-align: center; }
	.empty p { margin: 0; }
	.def { margin-bottom: var(--space-4); }
	.dh { display: flex; flex-wrap: wrap; align-items: flex-start; justify-content: space-between; gap: var(--space-3); }
	.dh h2, .dh p { margin: 0 0 var(--space-1); }
	.facts { display: grid; grid-template-columns: repeat(auto-fit, minmax(9rem, 1fr)); gap: var(--space-3); margin: var(--space-3) 0 0; }
	.facts dt { font-size: var(--text-sm); color: var(--color-text-muted); font-weight: var(--weight-bold); }
	.facts dd { margin: 0; font-weight: var(--weight-bold); font-size: var(--text-lg); }
	.facts small { font-size: var(--text-xs); font-weight: normal; color: var(--color-text-muted); }
	.oh { display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: var(--space-3); margin-bottom: var(--space-3); }
	.oh h2 { margin: 0; }
	.oh .btn { display: inline-flex; align-items: center; gap: var(--space-2); }
	.box { width: min(34rem, 100%); max-height: min(92dvh, 48rem); overflow-y: auto; overscroll-behavior: contain; display: grid; gap: var(--space-3); align-content: start; padding: var(--space-4); }
	.top { display: flex; align-items: center; justify-content: space-between; gap: var(--space-3); }
	.top h2 { margin: 0; font-size: var(--text-lg); }
	.x { width: 40px; height: 40px; display: grid; place-items: center; border: 0; border-radius: 50%; background: var(--color-primary-soft); color: var(--color-on-primary-soft); cursor: pointer; flex: none; }
	.policy { display: flex; flex-wrap: wrap; gap: var(--space-3); align-items: end; }
	.policy > :global(*) { flex: 1 1 10rem; }
	.policy .wide { flex-basis: 100%; }
	.lbl { display: block; margin-bottom: var(--space-2); font-weight: var(--weight-bold); }
	.chosen { display: flex; align-items: center; gap: var(--space-3); width: 100%; padding: var(--space-2) var(--space-3); border: 2px dashed var(--color-border); border-radius: var(--radius-sm); background: var(--color-surface); color: inherit; font: inherit; text-align: left; cursor: pointer; }
	.chosen:hover, .chosen:focus-visible { border-color: var(--color-text); }
	.chosen .tx { display: grid; flex: 1; min-width: 0; }
	.chosen .tx small { overflow-wrap: anywhere; }
	.chosen .chg { flex: none; color: var(--color-link); font-weight: var(--weight-bold); }
	.check :global(label) { display: flex; gap: var(--space-2); align-items: center; font-weight: normal; }
</style>
