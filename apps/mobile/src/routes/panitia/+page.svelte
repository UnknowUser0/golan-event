<script lang="ts">
	import { formatDate, formatTime } from '@golan/ui/format';
	import type { GolanEvent, Organization, Role } from '@golan/ui/types';
	import { api, friendly } from '#lib/api.ts';
	import * as gate from '#lib/gate.ts';

	type Row = { ev: GolanEvent; org: string; saved?: gate.Manifest | null; queued: number };
	let rows = $state<Row[]>([]);
	let device = $state(gate.deviceName());
	let error = $state('');
	let note = $state('');
	let loading = $state(true);
	let busy = $state('');

	// Owners and check-in staff run the gate (spec §11); finance does not.
	const gateRoles: Role[] = ['ROLE_OWNER', 'ROLE_STAFF_CHECKIN'];
	const soon = (e: GolanEvent) => Date.parse(e.endsAt) > Date.now() - 86_400_000;

	const local = (ev: GolanEvent, org: string): Row => ({ ev, org, saved: gate.manifest(ev.id), queued: gate.pending(ev.id).length });

	(async () => {
		try {
			const mine = await api<{ organizations?: Organization[]; roles?: Role[] }>('/api/v1/me/organizations');
			const orgs = (mine.organizations ?? []).filter((_, i) => gateRoles.includes(mine.roles?.[i] as Role));
			const lists = await Promise.all(
				orgs.map((o) =>
					api<{ events?: GolanEvent[] }>(`/api/v1/organizations/${encodeURIComponent(o.id)}/events`).then((r) =>
						(r.events ?? []).filter((e) => e.status === 'EVENT_STATUS_PUBLISHED' && soon(e)).map((e) => local(e, o.name))
					)
				)
			);
			rows = lists.flat().sort((a, b) => a.ev.startsAt.localeCompare(b.ev.startsAt));
		} catch (e) {
			error = friendly(e);
		} finally {
			loading = false;
		}
	})();

	async function prepare(r: Row) {
		busy = r.ev.id;
		note = error = '';
		try {
			const m = await gate.download(r.ev.id);
			note = `${m.tickets.length} tiket tersimpan. Pemindaian tetap jalan walau sinyal hilang.`;
		} catch (e) {
			error = friendly(e);
		}
		rows = rows.map((x) => (x.ev.id === r.ev.id ? local(x.ev, x.org) : x));
		busy = '';
	}

	async function upload(r: Row) {
		busy = r.ev.id;
		note = error = '';
		try {
			const dupes = await gate.sync(r.ev.id);
			note = dupes.length
				? `Terkirim. ${dupes.length} tiket ternyata sudah masuk di pintu lain, cek di dasbor web.`
				: 'Semua hasil check-in terkirim.';
		} catch (e) {
			error = friendly(e);
		}
		rows = rows.map((x) => (x.ev.id === r.ev.id ? local(x.ev, x.org) : x));
		busy = '';
	}
</script>

<a href="/profil" class="back">‹ Profil</a>
<h1>Mode panitia</h1>

<div class="field">
	<label for="device">Nama pintu atau HP ini</label>
	<input id="device" bind:value={device} onchange={() => gate.setDeviceName(device)} placeholder="Pintu A" maxlength="60" />
	<p class="hint">Muncul di dasbor check-in, supaya tahu tiket masuk lewat mana.</p>
</div>

{#if error}<p class="alert error" role="alert">{error}</p>{/if}
{#if note}<p class="alert ok" role="status">{note}</p>{/if}

{#if loading}
	<div class="card skeleton" aria-busy="true"></div>
{:else if !rows.length && !error}
	<p class="card muted">Belum ada acara yang bisa Anda pindai. Pemilik organisasi bisa menambahkan Anda sebagai staf check-in.</p>
{/if}

<ul class="stack list">
	{#each rows as r (r.ev.id)}
		<li class="card stack">
			<div>
				<strong>{r.ev.title}</strong><br />
				<span class="muted">{r.org} · {formatDate(r.ev.startsAt, r.ev.timezone)}, {formatTime(r.ev.startsAt, r.ev.timezone)}</span>
			</div>
			<p class="hint">
				{r.saved ? `Data offline: ${r.saved.tickets.length} tiket, diunduh ${formatTime(new Date(r.saved.savedAt).toISOString())}.` : 'Belum ada data offline. Unduh sebelum acara dimulai.'}
			</p>
			<div class="row actions">
				<button class="btn soft" onclick={() => prepare(r)} disabled={!!busy}>{r.saved ? 'Perbarui data' : 'Unduh data'}</button>
				<a class="btn" href="/panitia/pindai?event={encodeURIComponent(r.ev.id)}&judul={encodeURIComponent(r.ev.title)}">Mulai pindai</a>
			</div>
			{#if r.queued}
				<button class="btn ghost" onclick={() => upload(r)} disabled={!!busy}>Kirim {r.queued} hasil yang tertunda</button>
			{/if}
		</li>
	{/each}
</ul>

<style>
	.list { list-style: none; padding: 0; }
	.actions { flex-wrap: wrap; }
	.actions > * { flex: 1; }
	.back { display: inline-flex; min-height: var(--tap-min); align-items: center; }
	.skeleton { height: 160px; background: var(--color-primary-soft); }
</style>
