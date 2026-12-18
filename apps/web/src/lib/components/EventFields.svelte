<script lang="ts">
	import Select from '@golan/ui/Select.svelte';
	import DateTime from '@golan/ui/DateTime.svelte';
	import Check from '@golan/ui/Check.svelte';
	import Upload from './Upload.svelte';
	import { isoToLocal } from '@golan/ui/format';
	import type { GolanEvent } from '@golan/ui/types';
	let { ev, cover = '' }: { ev?: Partial<GolanEvent>; cover?: string } = $props();
	const tz = $derived(ev?.timezone || 'Asia/Jakarta');
	// Seeded once; the checkbox owns it afterwards.
	// svelte-ignore state_referenced_locally
	let online = $state(Boolean(ev?.venue?.onlineUrl));
	// svelte-ignore state_referenced_locally
	let war = $state(Boolean(ev?.waitingRoom));
</script>

<div class="field"><label for="title">Judul acara</label><input id="title" name="title" required minlength="3" maxlength="150" value={ev?.title ?? ''} /></div>
<div class="field"><label for="summary">Ringkasan (satu kalimat)</label><input id="summary" name="summary" maxlength="200" value={ev?.summary ?? ''} /></div>
<div class="field"><label for="description">Deskripsi</label><textarea id="description" name="description" maxlength="10000">{ev?.description ?? ''}</textarea></div>
<div class="cols">
	<div class="field"><label for="category">Kategori</label><input id="category" name="category" placeholder="Musik, Seminar, …" value={ev?.category ?? ''} /></div>
	<div class="field">
		<label for="timezone">Zona waktu</label>
		<Select id="timezone" name="timezone" value={tz} options={[{ value: 'Asia/Jakarta', label: 'WIB (Jakarta)' }, { value: 'Asia/Makassar', label: 'WITA (Makassar)' }, { value: 'Asia/Jayapura', label: 'WIT (Jayapura)' }]} />
	</div>
	<div class="field"><label for="startsAt">Mulai</label><DateTime id="startsAt" name="startsAt" required value={isoToLocal(ev?.startsAt, tz)} /></div>
	<div class="field"><label for="endsAt">Selesai</label><DateTime id="endsAt" name="endsAt" required value={isoToLocal(ev?.endsAt, tz)} /></div>
</div>
<div class="field"><Check name="online" bind:checked={online}>Acara online</Check></div>
{#if online}
	<div class="field"><label for="onlineUrl">Tautan acara (https)</label><input id="onlineUrl" name="onlineUrl" type="url" pattern="https://.*" required value={ev?.venue?.onlineUrl ?? ''} /></div>
{:else}
	<div class="cols">
		<div class="field"><label for="venueName">Nama tempat</label><input id="venueName" name="venueName" required value={ev?.venue?.name ?? ''} /></div>
		<div class="field"><label for="venueCity">Kota</label><input id="venueCity" name="venueCity" required value={ev?.venue?.city ?? ''} /></div>
	</div>
	<div class="field"><label for="venueAddress">Alamat</label><input id="venueAddress" name="venueAddress" value={ev?.venue?.address ?? ''} /></div>
{/if}
<Upload name="coverMediaId" label="Gambar sampul (16:9)" value={ev?.coverMediaId ?? ''} preview={cover} />
<div class="field"><Check name="waitingRoom" bind:checked={war}>Ruang tunggu (untuk acara yang diperkirakan war tiket)</Check></div>
{#if war}
	<div class="field">
		<label for="lottery">Cara antre</label>
		<Select id="lottery" name="lottery" value={ev?.lottery ? 'lottery' : 'fifo'} options={[{ value: 'fifo', label: 'Siapa cepat dia dapat' }, { value: 'lottery', label: 'Undian (gacha)' }]} />
		<p class="hint">Siapa cepat dia dapat: urutan sesuai waktu masuk ruang tunggu. Undian: semua yang masuk sebelum penjualan dibuka diacak urutannya.</p>
	</div>
{/if}

<style>
	.cols { display: grid; gap: var(--space-3); grid-template-columns: repeat(auto-fit, minmax(220px, 1fr)); }
</style>
