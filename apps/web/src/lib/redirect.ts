// Only same-site paths survive sign-in: an open redirect would let a link send
// people to a look-alike site right after they log in. `//x` and `/\x` are
// both read by browsers as another host.
export function safeBack(back: string | null): string {
	return back && /^\/(?![/\\])/.test(back) ? back : '/';
}
