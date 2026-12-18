<script lang="ts">
	import Icon from '@golan/ui/Icon.svelte';
	// Uploads straight to object storage with a presigned URL, then waits
	// for the virus scan. The form only gets the media id once it is READY.
	let {
		name,
		label,
		purpose = 'gambar',
		value = '',
		preview = ''
	}: { name: string; label: string; purpose?: 'gambar' | 'dokumen'; value?: string; preview?: string } = $props();

	const accept = $derived(purpose === 'gambar' ? 'image/jpeg,image/png,image/webp' : 'application/pdf,image/jpeg,image/png');
	// Seeded once from props; afterwards the uploader owns these values.
	// svelte-ignore state_referenced_locally
	let id = $state(value);
	// svelte-ignore state_referenced_locally
	let img = $state(preview);
	let msg = $state('');
	let busy = $state(false);

	async function post(url: string, data?: Record<string, string>) {
		const body = new FormData();
		for (const [k, v] of Object.entries(data ?? {})) body.set(k, v);
		const r = await fetch(url, { method: 'POST', body });
		if (!r.ok) throw new Error((await r.json().catch(() => null))?.message ?? 'Gagal mengunggah');
		return r.json();
	}

	let input = $state<HTMLInputElement>();
	let over = $state(false);

	async function pick(e: Event) {
		const file = (e.currentTarget as HTMLInputElement).files?.[0];
		if (!file) return;
		if (file.size > 10 * 1024 * 1024) {
			msg = 'Ukuran file maksimal 10 MB.';
			return;
		}
		busy = true;
		msg = 'Mengunggah…';
		try {
			const up = await post('/unggah', { purpose, contentType: file.type, size: String(file.size) });
			const put = await fetch(up.uploadUrl, { method: 'PUT', body: file, headers: { 'content-type': file.type } });
			if (!put.ok) throw new Error('Penyimpanan menolak file');
			await post(`/unggah/${up.id}`);
			msg = 'Memeriksa keamanan file…';
			for (let i = 0; i < 60; i++) {
				const s = await (await fetch(`/unggah/${up.id}`)).json();
				if (s.status === 'STATUS_READY') {
					id = up.id;
					img = s.urls?.card ?? '';
					msg = 'Siap.';
					return;
				}
				if (s.status === 'STATUS_INFECTED' || s.status === 'STATUS_REJECTED') throw new Error('File ditolak karena tidak aman atau formatnya tidak sesuai.');
				await new Promise((r) => setTimeout(r, Math.min(500 * (i + 1), 3000)));
			}
			throw new Error('Pemeriksaan terlalu lama. Coba lagi.');
		} catch (err) {
			msg = (err as Error).message;
		} finally {
			busy = false;
		}
	}
</script>

<div class="field">
	<label for="{name}-file">{label}</label>
	{#if img}<img src={img} alt="" width="400" height="225" />{/if}
	<input bind:this={input} id="{name}-file" class="sr-only" tabindex="-1" type="file" {accept} onchange={pick} disabled={busy} />
	<button
		type="button" class="drop" class:over disabled={busy} aria-label={label}
		onclick={() => input?.click()}
		ondragover={(e) => { e.preventDefault(); over = true; }} ondragleave={() => (over = false)}
		ondrop={(e) => { e.preventDefault(); over = false; const f = e.dataTransfer?.files?.[0]; if (f && input) { const dt = new DataTransfer(); dt.items.add(f); input.files = dt.files; input.dispatchEvent(new Event('change')); } }}
	>
		<Icon name="upload" size={20} /><span>{busy ? 'Memproses…' : img ? 'Ganti file' : 'Pilih file atau seret ke sini'}</span>
	</button>
	<input type="hidden" {name} value={id} />
	<p class="hint" aria-live="polite">{msg || (purpose === 'gambar' ? 'JPG, PNG atau WebP, maks. 10 MB.' : 'PDF, JPG atau PNG, maks. 10 MB.')}</p>
</div>

<style>
	.drop { display: flex; align-items: center; justify-content: center; gap: var(--space-2); width: 100%; min-height: 64px; border: 2px dashed var(--color-border); border-radius: var(--radius); background: var(--color-surface); color: var(--color-text); font: inherit; font-weight: var(--weight-bold); cursor: pointer; transition: border-color var(--duration-fast), background var(--duration-fast), translate var(--duration-base) var(--ease-out); }
	.drop:hover, .drop.over { border-color: var(--color-text); background: var(--color-primary-soft); translate: 0 -2px; }
	.drop:disabled { opacity: 0.6; cursor: progress; }
	.drop:focus-visible { outline: 3px solid var(--color-focus); outline-offset: 2px; }
	img { border-radius: var(--radius); margin-bottom: var(--space-2); max-width: min(100%, 320px); height: auto; aspect-ratio: 16 / 9; object-fit: cover; }
</style>
