// Uploads one image the way Upload.svelte does: a presigned PUT straight to object
// storage, then wait for the virus scan. Returns the media id once it is READY.
async function post(url: string, data?: Record<string, string>) {
	const body = new FormData();
	for (const [k, v] of Object.entries(data ?? {})) body.set(k, v);
	const r = await fetch(url, { method: 'POST', body });
	if (!r.ok) throw new Error((await r.json().catch(() => null))?.message ?? 'Gagal mengunggah');
	return r.json();
}

export async function uploadImage(file: Blob): Promise<string> {
	if (file.size > 10 * 1024 * 1024) throw new Error('Ukuran file maksimal 10 MB.');
	const up = await post('/unggah', { purpose: 'gambar', contentType: file.type, size: String(file.size) });
	// "mock:" is the dev mock's stand-in for object storage
	if (!String(up.uploadUrl).startsWith('mock:')) {
		const put = await fetch(up.uploadUrl, { method: 'PUT', body: file, headers: { 'content-type': file.type } });
		if (!put.ok) throw new Error('Penyimpanan menolak file');
	}
	await post(`/unggah/${up.id}`);
	for (let i = 0; i < 60; i++) {
		const s = await (await fetch(`/unggah/${up.id}`)).json();
		if (s.status === 'STATUS_READY') return up.id;
		if (s.status === 'STATUS_INFECTED' || s.status === 'STATUS_REJECTED') throw new Error('File ditolak karena tidak aman atau formatnya tidak sesuai.');
		await new Promise((r) => setTimeout(r, Math.min(500 * (i + 1), 3000)));
	}
	throw new Error('Pemeriksaan terlalu lama. Coba lagi.');
}
