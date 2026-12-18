// An in-app confirm dialog (replaces window.confirm) and a form action that uses it:
//   <form method="POST" use:confirmSubmit={'Batalkan pesanan?'}>
// The dialog is plain DOM built on demand, so it works from any page or app.
export function confirmDialog(message: string, ok = 'Ya, lanjutkan', cancel = 'Batal'): Promise<boolean> {
	return new Promise((resolve) => {
		const prev = document.activeElement as HTMLElement | null;
		const wrap = document.createElement('div');
		wrap.className = 'golan-modal';
		wrap.innerHTML = `<div class="golan-modal-box" role="alertdialog" aria-modal="true" aria-label="Konfirmasi"><p></p><div class="golan-modal-act"><button type="button" class="btn ghost" data-x="0"></button><button type="button" class="btn sun" data-x="1"></button></div></div>`;
		wrap.querySelector('p')!.textContent = message;
		const [no, yes] = wrap.querySelectorAll<HTMLButtonElement>('button');
		no.textContent = cancel;
		yes.textContent = ok;
		const done = (v: boolean) => { document.removeEventListener('keydown', key, true); prev?.focus(); resolve(v);
			// fade out, then remove; the reduced-motion rule makes this instant
			wrap.classList.add('out');
			wrap.addEventListener('animationend', () => wrap.remove(), { once: true });
			setTimeout(() => wrap.remove(), 400);
		};
		const key = (e: KeyboardEvent) => {
			if (e.key === 'Escape') { e.preventDefault(); done(false); }
			if (e.key === 'Tab') { e.preventDefault(); (document.activeElement === yes ? no : yes).focus(); }
		};
		wrap.addEventListener('pointerdown', (e) => e.target === wrap && done(false));
		no.onclick = () => done(false);
		yes.onclick = () => done(true);
		document.addEventListener('keydown', key, true);
		document.body.append(wrap);
		no.focus();
	});
}

export function confirmSubmit(form: HTMLFormElement, message: string) {
	let ok = false;
	const on = async (e: SubmitEvent) => {
		if (ok) { ok = false; return; }
		e.preventDefault();
		e.stopImmediatePropagation();
		if (await confirmDialog(message)) { ok = true; form.requestSubmit(e.submitter); }
	};
	form.addEventListener('submit', on, true);
	return { update(m: string) { message = m; }, destroy: () => form.removeEventListener('submit', on, true) };
}
