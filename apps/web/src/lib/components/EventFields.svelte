<script lang="ts">
	import Upload from './Upload.svelte';
	import { isoToLocal } from '@golan/ui/format';
	import type { GolanEvent } from '@golan/ui/types';
	let { ev, cover = '' }: { ev?: Partial<GolanEvent>; cover?: string } = $props();
	const tz = $derived(ev?.timezone || 'Asia/Jakarta');
	// Seeded once; the checkbox owns it afterwards.
	// svelte-ignore state_referenced_locally
	let online = $state(Boolean(ev?.venue?.onlineUrl));
</script>

<div class="field"><label for="title">Judul acara</label><input id="title" name="title" required minlength="3" maxlength="150" value={ev?.title ?? ''} /></div>
<div class="field"><label for="summary">Ringkasan (satu kalimat)</label><input id="summary" name="summary" maxlength="200" value={ev?.summary ?? ''} /></div>
<div class="field"><label for="description">Deskripsi</label><textarea id="description" name="description" maxlength="10000">{ev?.description ?? ''}</textarea></div>
<div class="cols">
	<div class="field"><label for="category">Kategori</label><input id="category" name="category" placeholder="Musik, Seminar, …" value={ev?.category ?? ''} /></div>
	<div class="field">
		<label for="timezone">Zona waktu</label>
		<select id="timezone" name="timezone">
			<option value="Asia/Jakarta" selected={tz === 'Asia/Jakarta'}>WIB (Jakarta)</option>
			<option value="Asia/Makassar" selected={tz === 'Asia/Makassar'}>WITA (Makassar)</option>
			<option value="Asia/Jayapura" selected={tz === 'Asia/Jayapura'}>WIT (Jayapura)</option>
		</select>
	</div>
	<div class="field"><label for="startsAt">Mulai</label><input id="startsAt" name="startsAt" type="datetime-local" required value={isoToLocal(ev?.startsAt, tz)} /></div>
	<div class="field"><label for="endsAt">Selesai</label><input id="endsAt" name="endsAt" type="datetime-local" required value={isoToLocal(ev?.endsAt, tz)} /></div>
</div>
<div class="field check"><input id="online" name="online" type="checkbox" bind:checked={online} /><label for="online">Acara online</label></div>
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
<div class="field check">
	<input id="waitingRoom" name="waitingRoom" type="checkbox" checked={ev?.waitingRoom ?? false} />
	<label for="waitingRoom">Ruang tunggu (untuk acara yang diperkirakan war tiket)</label>
</div>

<style>
	.cols { display: grid; gap: var(--space-3); grid-template-columns: repeat(auto-fit, minmax(220px, 1fr)); }
	.check { display: flex; gap: var(--space-2); align-items: center; }
	.check input { width: auto; min-height: 0; }
	.check label { margin: 0; font-size: var(--text-base); font-weight: var(--weight-medium); }
</style>
