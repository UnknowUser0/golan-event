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
	// Mobile browsers fire resize when the address bar slides away; only a width change (rotation) should close.
	const w0 = innerWidth;
	const resize = () => { if (innerWidth !== w0) opts.close(); };
	addEventListener('resize', resize);
	// A menu that survives in a persistent layout (header) must not outlive the page it was opened on.
	const nav = (e: Event) => { if ((e.target as Element).closest?.('a[href]')) opts.close(); };
	pop.addEventListener('click', nav);
	addEventListener('popstate', opts.close);
	return {
		destroy() {
			removeEventListener('pointerdown', away, true); removeEventListener('scroll', scroll, true); removeEventListener('resize', resize);
			removeEventListener('popstate', opts.close);
			pop.remove(); // it lives in <body>, so make sure it never outlasts its owner
		}
	};
}

// Moves a node to <body> (modals): fixed layers there are never clipped or shifted by a page ancestor.
export function portal(node: HTMLElement) {
	document.body.append(node);
	return { destroy: () => node.remove() };
}
