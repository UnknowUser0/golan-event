// The workspaces a signed-in person can open. Roles and permissions come from the
// API (`me.roles`, `me.permissions`), so a role created later in /admin/peran shows
// the right menu without a code change here.
export type Me = { roles?: string[]; permissions?: string[]; onboarded?: boolean } | null | undefined;
export type WsLink = { href: string; label: string; icon: string; perm?: string };
export type Workspace = { id: string; label: string; icon: string; home: string; prefixes: string[]; links: WsLink[]; allow: (me: Me) => boolean };

export const can = (me: Me, perm: string) => !!me && (!!me.roles?.includes('super_admin') || !!me.permissions?.includes(perm));

export const WORKSPACES: Workspace[] = [
	{
		id: 'pengguna', label: 'Saya', icon: 'user', home: '/dasbor', prefixes: ['/dasbor', '/tiket', '/tersimpan', '/keranjang', '/pesanan'],
		links: [{ href: '/dasbor', label: 'Dasbor', icon: 'home' }, { href: '/tiket', label: 'Tiket saya', icon: 'ticket' }, { href: '/tersimpan', label: 'Tersimpan', icon: 'star' }, { href: '/keranjang', label: 'Keranjang', icon: 'cart' }, { href: '/pesanan', label: 'Pesanan', icon: 'wallet' }],
		allow: (me) => !!me
	},
	{
		id: 'penyelenggara', label: 'Penyelenggara', icon: 'building', home: '/penyelenggara', prefixes: ['/penyelenggara'],
		links: [{ href: '/penyelenggara', label: 'Organisasi saya', icon: 'building' }],
		allow: (me) => !!me
	},
	{
		id: 'admin', label: 'Admin', icon: 'shield', home: '/admin', prefixes: ['/admin'],
		links: [
			{ href: '/admin', label: 'Dasbor', icon: 'home' },
			{ href: '/admin/verifikasi', label: 'Verifikasi', icon: 'check', perm: 'org.verify' },
			{ href: '/admin/pengguna', label: 'Pengguna', icon: 'users', perm: 'users.read' },
			{ href: '/admin/keuangan', label: 'Keuangan', icon: 'chart', perm: 'fee.manage' },
			{ href: '/admin/payout', label: 'Pencairan', icon: 'wallet', perm: 'payout.manage' },
			{ href: '/admin/biaya-platform', label: 'Biaya platform', icon: 'settings', perm: 'fee.manage' },
			{ href: '/admin/mitra', label: 'Mitra', icon: 'building', perm: 'org.verify' },
			{ href: '/admin/moderasi', label: 'Moderasi', icon: 'shield', perm: 'moderation.manage' },
			{ href: '/admin/audit', label: 'Log audit', icon: 'list', perm: 'audit.read' },
			{ href: '/admin/peran', label: 'Peran dan izin', icon: 'key', perm: 'roles.manage' }
		],
		allow: (me) => !!me && (!!me.roles?.includes('super_admin') || !!me.permissions?.length)
	}
];

export const workspacesFor = (me: Me) => WORKSPACES.filter((w) => w.allow(me));
export const linksFor = (w: Workspace, me: Me) => w.links.filter((l) => !l.perm || can(me, l.perm));
export const workspaceAt = (path: string) => WORKSPACES.find((w) => w.prefixes.some((p) => path === p || path.startsWith(p + '/')));
