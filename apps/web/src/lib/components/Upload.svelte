<script lang="ts">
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
	<input id="{name}-file" type="file" {accept} onchange={pick} disabled={busy} />
	<input type="hidden" {name} value={id} />
	<p class="hint" aria-live="polite">{msg || (purpose === 'gambar' ? 'JPG, PNG atau WebP, maks. 10 MB.' : 'PDF, JPG atau PNG, maks. 10 MB.')}</p>
</div>

<style>
	img { border-radius: var(--radius); margin-bottom: var(--space-2); max-width: 400px; aspect-ratio: 16 / 9; object-fit: cover; }
</style>
