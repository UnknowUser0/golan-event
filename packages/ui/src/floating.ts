// Shared by Select and DateTime: a popup that is fixed to the viewport (so no
// card or hero can clip it), placed under its button, flipped above when short of room.
export function floating(pop: HTMLElement, opts: { anchor: HTMLElement; close: () => void; max?: number }) {
	// Moved to <body>: an ancestor with a view-transition-name (the workspace <main>) or a transform
	// becomes the containing block of fixed children and would clip or shift the popup.
	document.body.append(pop);
	const place = () => {
		const r = opts.anchor.getBoundingClientRect();
		// tall lists scroll inside the popup instead of filling the screen
		pop.style.maxHeight = `${Math.min(innerHeight - 16, opts.max ?? 320)}px`;
		pop.style.overscrollBehavior = 'contain';
		pop.style.overflowY = 'auto';
		const h = pop.offsetHeight;
		const below = innerHeight - r.bottom;
		const up = below < h + 12 && r.top > below;
		const top = up ? r.top - h - 6 : r.bottom + 6;
		pop.style.left = `${Math.max(8, Math.min(r.left, innerWidth - pop.offsetWidth - 8))}px`;
		// never run off the screen: slide up/down to fit, even if it then covers the field
		pop.style.top = `${Math.max(8, Math.min(top, innerHeight - h - 8))}px`;
		pop.style.minWidth = `${r.width}px`;
	};
	place();
	const away = (e: Event) => {
		if (!pop.contains(e.target as Node) && !opts.anchor.contains(e.target as Node)) opts.close();
	};
	const scroll = (e: Event) => { if (!pop.contains(e.target as Node)) opts.close(); };
	addEventListener('pointerdown', away, true);
	addEventListener('scroll', scroll, true);
	addEventListener('resize', opts.close);
	return { destroy() { removeEventListener('pointerdown', away, true); removeEventListener('scroll', scroll, true); removeEventListener('resize', opts.close); } };
}
