// Dev mode: a stand-in for the Envoy gateway so every page can be designed and
// clicked through without any backend (npm run dev:mock). It answers the same
// JSON the gateway would, from the fixtures below. State is not persisted:
// writes succeed and return plausible data, except orders and the waiting room,
// which are kept in memory so the whole buy flow can be walked.
// Never active in production (hooks.server.ts refuses to start with both).
import type { RequestEvent } from '@sveltejs/kit';
import type {
	AuditEntry, Batch, CheckinStats, EventHit, GolanEvent, Member, Order, Organization, PayoutPolicy,
	QueueStatus, Role, Tier, Ticket, User
} from '@golan/ui/types';
import { ApiError } from './api.ts';

export type DevRole = 'tamu' | 'baru' | 'pengguna' | 'penyelenggara' | 'admin';
export const DEV_COOKIE = 'golan-dev';
export const devRole = (e: Pick<RequestEvent, 'cookies'>): DevRole => {
	const v = e.cookies.get(DEV_COOKIE);
	return v === 'tamu' || v === 'admin' || v === 'baru' || v === 'penyelenggara' ? v : 'pengguna';
};

const DAY = 86_400_000;
const at = (days: number, hour = 19) => {
	const d = new Date(Date.now() + days * DAY);
	d.setUTCHours(hour - 7, 0, 0, 0); // WIB
	return d.toISOString();
};
const m = (n: number) => ({ idr: String(n) });
// Mock images: ids starting "img-" resolve to a drawn SVG, everything else to nothing.
const placeholder = (id: string) => {
	if (!id.startsWith('img-')) return {};
	const banner = id.includes('banner');
	const svg = banner
		? "<svg xmlns='http://www.w3.org/2000/svg' width='1600' height='400'><rect width='1600' height='400' fill='#1538D6'/><circle cx='1350' cy='80' r='220' fill='#FF2E7E'/><circle cx='300' cy='420' r='200' fill='#F5B700'/><rect x='700' y='120' width='260' height='40' rx='20' fill='#FF5A1F'/></svg>"
		: "<svg xmlns='http://www.w3.org/2000/svg' width='200' height='200'><rect width='200' height='200' fill='#0E1330'/><circle cx='100' cy='100' r='56' fill='#F5B700'/><rect x='84' y='60' width='32' height='80' rx='16' fill='#0E1330'/></svg>";
	const u = `data:image/svg+xml;utf8,${encodeURIComponent(svg)}`;
	return { thumb: u, card: u, original: u, avatar: u, square: u, banner: u, full: u };
};
// Deterministic pseudo-sales over the last 14 days so the charts have a shape.
const salesOrders = (seed: number): Order[] => Array.from({ length: 36 }, (_, i) => {
	const day = (i * 7 + seed * 3) % 14;
	const base = ORDERS.get('ord-1')!;
	return { ...base, id: `s-${seed}-${i}`, quantity: 1 + ((i + seed) % 3), paidAt: new Date(Date.now() - day * DAY - ((i * 37) % 600) * 60_000).toISOString(), createdAt: new Date(Date.now() - day * DAY).toISOString() };
});
const uuid = (n: number) => `00000000-0000-4000-8000-${String(n).padStart(12, '0')}`;

// ---------------------------------------------------------------- people
const CATALOG = [
	['users.read', 'Melihat daftar pengguna'], ['audit.read', 'Membaca log audit'], ['org.verify', 'Memverifikasi (KYC) penyelenggara'],
	['moderation.manage', 'Menyembunyikan dan menayangkan kembali acara'], ['payout.manage', 'Mengatur dan menyetujui pencairan dana'],
	['fee.manage', 'Mengubah biaya platform'], ['media.review', 'Melihat dokumen pribadi untuk verifikasi'], ['roles.manage', 'Mengatur peran dan pemegangnya']
].map(([id, description]) => ({ id, description }));
const ME: User = { id: uuid(1), email: 'dewi@example.com', name: 'Dewi Lestari', picture: '', roles: ['user'], permissions: [], onboarded: true, phoneVerified: false, birthDate: '1998-04-12', gender: 'female', country: 'Indonesia', city: 'Bandung' };
const NEWBIE: User = { ...ME, id: uuid(5), onboarded: false, birthDate: '', gender: '', country: '', city: '' };
const ORGANIZER: User = { ...ME, id: uuid(6), name: 'Raka Mahendra', email: 'raka@example.com', roles: ['user'] };
let setupNeeded = true;
const meOf = (r: DevRole) => (r === 'admin' ? ADMIN : r === 'baru' ? NEWBIE : r === 'penyelenggara' ? ORGANIZER : ME);
const ADMIN: User = { ...ME, id: uuid(2), email: 'admin@example.com', name: 'Admin Golan', roles: ['user', 'super_admin'], permissions: CATALOG.map((c) => c.id) };
type MockRole = { id: string; name: string; description: string; system: boolean; permissions: string[] };
const ROLES: MockRole[] = [
	{ id: 'user', name: 'Pengguna', description: 'Semua akun. Membeli tiket.', system: true, permissions: [] },
	{ id: 'admin', name: 'Admin', description: 'Mengelola platform sehari-hari.', system: true, permissions: CATALOG.filter((c) => c.id !== 'roles.manage').map((c) => c.id) },
	{ id: 'super_admin', name: 'Super admin', description: 'Boleh semuanya, termasuk mengatur peran.', system: true, permissions: CATALOG.map((c) => c.id) }
];
const HELD = new Map<string, string[]>([[ADMIN.id, ['super_admin']], [uuid(3), ['admin']]]);
const FIRST = ['Andi', 'Budi', 'Citra', 'Dian', 'Eka', 'Farah', 'Gilang', 'Hana', 'Indra', 'Jihan'];
const LAST = ['Saputra', 'Wijaya', 'Hartono', 'Kusuma', 'Nasution', 'Siregar'];
// Enough accounts to need three pages at 20 per page.
const MANY: User[] = Array.from({ length: 52 }, (_, i) => ({ ...ME, id: uuid(200 + i), name: `${FIRST[i % 10]} ${LAST[i % 6]}`, email: `${FIRST[i % 10].toLowerCase()}.${i}@example.com`, createdAt: at(-i - 1), emailVerified: true, phone: i % 3 ? '+62 812-****-789' : '', phoneVerified: i % 3 > 0 }));
const USERS = () => [ME, ADMIN, { ...ME, id: uuid(3), name: 'Bagas Pratama', email: 'bagas@example.com' }, { ...ME, id: uuid(4), name: 'Sari Wulandari', email: 'sari@example.com' }, ...MANY]
	.map((u) => ({ ...u, createdAt: u.createdAt ?? at(-60), emailVerified: true, roles: ['user', ...(HELD.get(u.id) ?? [])] }));
/** Cursor paging like the real list endpoints: the token is just "where to start". */
const slice = <T,>(all: T[], q: URLSearchParams) => {
	const size = Math.min(Number(q.get('pageSize') ?? 50) || 50, 100);
	const from = Number(q.get('pageToken') ?? 0) || 0;
	return { rows: all.slice(from, from + size), nextPageToken: from + size < all.length ? String(from + size) : '' };
};
const roleView = (r: MockRole) => ({ ...r, members: [...HELD.values()].filter((v) => v.includes(r.id)).length });

const ORGS: Organization[] = [
	{ id: 'org-1', slug: 'senandika', name: 'Senandika Musik', description: 'Kolektif penyelenggara konser dan pertunjukan kecil di Jakarta dan Bandung.', logoMediaId: 'img-logo', bannerMediaId: 'img-banner', topics: ['musik', 'budaya'], kycStatus: 'KYC_STATUS_APPROVED', orgType: 'cv', country: 'Indonesia', city: 'Jakarta Selatan', address: 'Jl. Kemang Raya No. 12', postalCode: '12730', contactEmail: 'halo@org-1.example.com', contactPhone: '081234567890', picName: 'Raka Mahendra', foundedOn: '2019-03-17' },
	{ id: 'org-2', slug: 'kopi-nusantara', name: 'Kopi Nusantara Collective', description: 'Lokakarya dan pasar kopi keliling.', logoMediaId: '', topics: ['kuliner'], kycStatus: 'KYC_STATUS_PENDING', orgType: 'community', country: 'Indonesia', city: 'Bandung', address: 'Jl. Braga No. 30', postalCode: '12730', contactEmail: 'halo@org-2.example.com', contactPhone: '081234567890', picName: 'Sinta Wulandari' },
	{ id: 'org-3', slug: 'dev-nusantara', name: 'Komunitas Dev Nusantara', description: 'Konferensi dan meetup pengembang.', logoMediaId: '', topics: ['teknologi', 'game'], kycStatus: 'KYC_STATUS_APPROVED', orgType: 'pt', country: 'Indonesia', city: 'Jakarta Pusat', address: 'Jl. Thamrin No. 8', postalCode: '12730', contactEmail: 'halo@org-3.example.com', contactPhone: '081234567890', picName: 'Bagas Pratama' }
];
const MY_ROLES: Role[] = ['ROLE_OWNER', 'ROLE_FINANCE'];
const MEMBERS: Member[] = [
	{ userId: ME.id, email: ME.email, name: ME.name, role: 'ROLE_OWNER' },
	{ userId: uuid(3), email: 'bagas@example.com', name: 'Bagas Pratama', role: 'ROLE_FINANCE' },
	{ userId: uuid(4), email: 'sari@example.com', name: 'Sari Wulandari', role: 'ROLE_STAFF_CHECKIN' }
];

// ---------------------------------------------------------------- events
const tier = (eventId: string, n: number, name: string, price: number, quota: number, extra: Partial<Tier> = {}): Tier => ({
	id: `${eventId}-t${n}`, eventId, name, description: n === 1 ? 'Masuk umum.' : 'Akses lebih dekat dengan panggung.', price: m(price), quota, perAccountLimit: 4, sortOrder: n, ...extra
});
const venue = (name: string, city: string) => ({ name, city, address: `Jl. Contoh No. ${name.length}, ${city}` });
const ev = (n: number, p: Partial<GolanEvent> & Pick<GolanEvent, 'title' | 'slug' | 'category' | 'startsAt' | 'organizationId'>): GolanEvent => ({
	id: `ev-${n}`, summary: '', description: '', endsAt: new Date(Date.parse(p.startsAt) + 4 * 3_600_000).toISOString(), timezone: 'Asia/Jakarta',
	coverMediaId: `cover-${n}`, status: 'EVENT_STATUS_PUBLISHED', tiers: [], waitingRoom: false, ...p
});

const EVENTS: GolanEvent[] = [
	ev(1, {
		title: 'Senandika Malam: Live in Jakarta', slug: 'senandika-malam', category: 'Musik', organizationId: 'org-1', startsAt: at(3), venue: venue('Istora Senayan', 'Jakarta'),
		summary: 'Satu malam penuh lagu lama dan baru, dibawakan langsung bersama band penuh.', waitingRoom: true,
		description: 'Senandika kembali dengan set panjang dua jam. Pintu dibuka pukul 17.30. Penjualan memakai ruang tunggu supaya adil untuk semua orang.',
		tiers: [tier('ev-1', 1, 'Reguler', 350_000, 800), tier('ev-1', 2, 'VIP', 750_000, 100)],
		speakers: [{ name: 'Rani Pramesti', title: 'Vokal', bio: 'Penyanyi dan penulis lagu.', photoMediaId: '' }],
		rundown: [{ startsAt: at(3, 17), endsAt: at(3, 19), title: 'Pintu dibuka', description: 'Masuk dan cari tempat.' }, { startsAt: at(3, 19), endsAt: at(3, 21), title: 'Set utama', description: 'Dua jam tanpa jeda.' }]
	}),
	ev(2, {
		title: 'Lokakarya Seduh Kopi Nusantara', slug: 'lokakarya-seduh-kopi', category: 'Workshop', organizationId: 'org-2', startsAt: at(5, 10), venue: venue('Kedai Hulu', 'Bandung'),
		summary: 'Belajar menyeduh lima metode dengan biji dari lima pulau.', description: 'Kelas kecil, maksimal dua puluh peserta. Alat disediakan.',
		tiers: [tier('ev-2', 1, 'Peserta', 150_000, 20)]
	}),
	ev(3, {
		title: 'Jazz di Taman Kota', slug: 'jazz-taman-kota', category: 'Jazz', organizationId: 'org-1', startsAt: at(9, 16), venue: venue('Taman Menteng', 'Yogyakarta'),
		summary: 'Piknik sore dengan tiga kuartet jazz lokal.', description: 'Bawa alas duduk. Makanan dan minuman dijual di lokasi.',
		tiers: [tier('ev-3', 1, 'Masuk bebas', 0, 600)]
	}),
	ev(4, {
		title: 'Festival Jajanan Malam', slug: 'festival-jajanan-malam', category: 'Kuliner', organizationId: 'org-2', startsAt: at(11, 17), venue: venue('Lapangan Blok M', 'Surabaya'),
		summary: 'Enam puluh lapak jajanan dari seluruh kota.', description: 'Tiket masuk sudah termasuk kupon jajan lima belas ribu.',
		tiers: [tier('ev-4', 1, 'Tiket masuk', 50_000, 2000)]
	}),
	ev(5, {
		title: 'Konferensi Pengembang Nusantara', slug: 'konferensi-pengembang', category: 'Seminar', organizationId: 'org-3', startsAt: at(20, 9), venue: venue('JCC Senayan', 'Jakarta'),
		summary: 'Satu hari penuh pembicaraan tentang membangun perangkat lunak di Indonesia.', description: 'Dua jalur, dua belas pembicara, makan siang termasuk.',
		tiers: [tier('ev-5', 1, 'Umum', 250_000, 300), tier('ev-5', 2, 'Pelajar', 100_000, 100)]
	}),
	ev(6, {
		title: 'Pesta Rakyat Akhir Tahun', slug: 'pesta-rakyat', category: 'Festival', organizationId: 'org-1', startsAt: at(25, 15), venue: venue('Lapangan Renon', 'Denpasar'),
		summary: 'Panggung terbuka, kembang api, dan seribu lampion.', description: 'Penjualan dibuka lewat ruang tunggu.', waitingRoom: true,
		tiers: [tier('ev-6', 1, 'Reguler', 200_000, 5000, { saleStartsAt: new Date(Date.now() + 2 * 3_600_000).toISOString() })]
	}),
	ev(7, {
		title: 'Malam Puisi Kota Tua', slug: 'malam-puisi', category: 'Seni', organizationId: 'org-1', startsAt: at(30), venue: venue('Galeri Lorong', 'Semarang'),
		status: 'EVENT_STATUS_DRAFT', summary: 'Draf: belum tayang.', tiers: [tier('ev-7', 1, 'Umum', 40_000, 80)]
	}),
	ev(8, {
		title: 'Bazar Barang Bekas Kilat', slug: 'bazar-kilat', category: 'Kuliner', organizationId: 'org-2', startsAt: at(7), venue: venue('Gedung Serbaguna', 'Medan'),
		status: 'EVENT_STATUS_HIDDEN', moderationReason: 'Deskripsi memuat klaim yang menyesatkan.', summary: 'Disembunyikan moderator.', tiers: [tier('ev-8', 1, 'Umum', 20_000, 300)]
	})
];
// Multi-day sample: the conference runs 2 days, the student tier is day 1 only. The festival draws its line.
{
	const conf = EVENTS.find((e) => e.id === 'ev-5')!;
	conf.endsAt = new Date(Date.parse(conf.startsAt) + 30 * 3_600_000).toISOString();
	conf.tiers![1].day = 1;
	EVENTS.find((e) => e.id === 'ev-6')!.lottery = true;
}
const SAVED = new Set<string>(['ev-6']);
// Seats left per tier: one almost gone, one sold out, rest open.
const LEFT: Record<string, number> = { 'ev-1-t1': 60, 'ev-1-t2': 0, 'ev-2-t1': 14, 'ev-3-t1': 480, 'ev-4-t1': 1700, 'ev-5-t1': 0, 'ev-5-t2': 0, 'ev-6-t1': 5000 };
const published = () => EVENTS.filter((e) => e.status === 'EVENT_STATUS_PUBLISHED');
const findEvent = (ref: string) => EVENTS.find((e) => e.id === ref || e.slug === ref);
const minPrice = (e: GolanEvent) => (e.tiers.length ? m(Math.min(...e.tiers.map((t) => Number(t.price?.idr ?? 0)))) : undefined);
const hit = (e: GolanEvent): EventHit => ({
	id: e.id, slug: e.slug, title: e.title, summary: e.summary, category: e.category, city: e.venue?.city ?? '', venueName: e.venue?.name ?? '', startsAt: e.startsAt, endsAt: e.endsAt,
	timezone: e.timezone, coverMediaId: e.coverMediaId, minPrice: minPrice(e), online: false, waitingRoom: e.waitingRoom, organizationId: e.organizationId, distanceM: '0'
});
const facet = (xs: string[]) => [...new Set(xs)].map((value) => ({ value, count: String(xs.filter((x) => x === value).length) }));

// ---------------------------------------------------------------- orders and tickets
const TICKET_BASE: Omit<Ticket, 'id' | 'orderId' | 'eventId' | 'eventTitle' | 'eventStartsAt' | 'eventEndsAt' | 'tierName' | 'code' | 'status' | 'transferToEmail'> = { holderName: ME.name };
const tk = (n: number, e: GolanEvent, tierName: string, status: Ticket['status'], transferToEmail = ''): Ticket => ({
	...TICKET_BASE, id: uuid(100 + n), orderId: `ord-${n}`, eventId: e.id, eventTitle: e.title, eventStartsAt: e.startsAt, eventEndsAt: e.endsAt, tierName,
	code: `GLN-${['7F3K', 'Q92M', 'B4XD', 'T6WH'][n % 4]}`, status, transferToEmail
});
const TICKETS: Ticket[] = [
	tk(1, EVENTS[0], 'Reguler', 'TICKET_STATUS_VALID'),
	tk(2, EVENTS[2], 'Masuk bebas', 'TICKET_STATUS_VALID'),
	tk(3, EVENTS[3], 'Tiket masuk', 'TICKET_STATUS_TRANSFER_PENDING', 'rafi@example.com'),
	tk(4, EVENTS[4], 'Umum', 'TICKET_STATUS_USED')
];
const orderOf = (n: number, e: GolanEvent, tierName: string, qty: number, price: number, status: Order['status'], ageMin: number): Order => ({
	id: `ord-${n}`, eventId: e.id, organizationId: e.organizationId, tierId: e.tiers[0].id, eventTitle: e.title, tierName, quantity: qty, unitPrice: m(price), discount: m(0),
	total: m(price * qty), platformFee: m(Math.round(price * qty * 0.05)), status, promoCode: '', createdAt: new Date(Date.now() - ageMin * 60_000).toISOString(),
	paidAt: status === 'ORDER_STATUS_ISSUED' ? new Date(Date.now() - (ageMin - 1) * 60_000).toISOString() : undefined, buyerEmail: ME.email, buyerName: ME.name
});
const ORDERS = new Map<string, Order>([
	['ord-1', orderOf(1, EVENTS[0], 'Reguler', 2, 350_000, 'ORDER_STATUS_ISSUED', 3000)],
	['ord-2', orderOf(2, EVENTS[2], 'Masuk bebas', 1, 0, 'ORDER_STATUS_ISSUED', 2500)],
	['ord-3', orderOf(3, EVENTS[3], 'Tiket masuk', 1, 50_000, 'ORDER_STATUS_ISSUED', 2000)],
	['ord-4', orderOf(4, EVENTS[4], 'Umum', 1, 250_000, 'ORDER_STATUS_REFUND_PENDING', 1500)],
	['ord-5', orderOf(5, EVENTS[1], 'Peserta', 1, 150_000, 'ORDER_STATUS_EXPIRED', 900)],
	['ord-6', { ...orderOf(6, EVENTS[0], 'VIP', 1, 750_000, 'ORDER_STATUS_PENDING_PAYMENT', 2), expiresAt: new Date(Date.now() + 40 * 60_000).toISOString() }]
]);
let orderSeq = 100;
const QR_STRING = '00020101021226610016ID.CO.QRIS.WWW0118936009153000000000215030000000000001520454995303360540810000000005802ID5906GOLAN6007Jakarta62070703A0163040000';
function withCharge(o: Order): Order {
	if (o.status !== 'ORDER_STATUS_PENDING_PAYMENT' || o.id === 'ord-6') return o; // ord-6 stays in the cart
	// A pending order "gets paid" 20 seconds after it was made, so the flow can be walked.
	if (Date.now() - Date.parse(o.createdAt) > 20_000) return { ...o, status: 'ORDER_STATUS_ISSUED', paidAt: new Date().toISOString() };
	return { ...o, charge: { orderId: o.id, status: 'PENDING', amount: o.total, qrString: QR_STRING, qrUrl: '', expiresAt: o.expiresAt } };
}

// ---------------------------------------------------------------- waiting room
const joined = new Map<string, number>();
function queue(eventId: string): QueueStatus {
	const serverTime = new Date().toISOString();
	const e = findEvent(eventId);
	const opens = e?.tiers[0]?.saleStartsAt;
	if (opens && Date.parse(opens) > Date.now()) return { state: 'QUEUE_STATE_WAITING_FOR_OPEN', opensAt: opens, serverTime };
	const t = joined.get(eventId);
	if (t === undefined) return { state: 'QUEUE_STATE_NOT_JOINED', total: '1284', serverTime };
	const ahead = Math.max(0, 1284 - Math.floor(((Date.now() - t) / 1000) * 60)); // clears in about 21 s
	if (ahead > 0) return { state: 'QUEUE_STATE_WAITING', ahead: String(ahead), total: '1284', position: String(ahead + 1), serverTime, realtimeChannel: '', realtimeToken: '' };
	return { state: 'QUEUE_STATE_ADMITTED', admissionToken: 'dev-token', admissionExpiresAt: new Date(Date.now() + 10 * 60_000).toISOString(), serverTime };
}

// ---------------------------------------------------------------- finance and admin
const POLICY: PayoutPolicy = { payoutDayOfMonth: 25, cutoffTime: '17:00', timezone: 'Asia/Jakarta', holdDaysAfterEvent: 3, minWithdrawalAmount: m(100_000), shiftToNextBusinessDay: true, updatedAt: at(-30), updatedBy: 'admin@example.com' };
const BATCHES: Batch[] = [
	{ id: 'bat-1', organizationId: 'org-1', period: '2026-11', amount: m(12_450_000), status: 'BATCH_STATUS_AWAITING_APPROVAL', makerId: ADMIN.id, bankCode: 'BCA', accountLast4: '4821', withdrawals: 3, createdAt: at(-2) },
	{ id: 'bat-2', organizationId: 'org-3', period: '2026-10', amount: m(8_200_000), status: 'BATCH_STATUS_COMPLETED', referenceNo: 'MID-88213', makerId: ADMIN.id, approverId: uuid(9), bankCode: 'BNI', accountLast4: '0077', withdrawals: 2, createdAt: at(-33) },
	{ id: 'bat-3', organizationId: 'org-2', period: '2026-10', amount: m(1_900_000), status: 'BATCH_STATUS_FAILED', error: 'Nomor rekening tidak valid', makerId: ADMIN.id, bankCode: 'BRI', accountLast4: '1190', withdrawals: 1, createdAt: at(-34) }
];
const AUDIT: AuditEntry[] = [
	{ id: 'a1', service: 'organizer-svc', actorId: ADMIN.id, actorEmail: ADMIN.email, action: 'kyc.review', targetType: 'organization', targetId: 'org-1', detailJson: '{"approve":true}', at: at(-5) },
	{ id: 'a2', service: 'event-svc', actorId: ADMIN.id, actorEmail: ADMIN.email, action: 'event.moderate', targetType: 'event', targetId: 'ev-8', detailJson: '{"hide":true}', at: at(-3) },
	{ id: 'a3', service: 'payout-svc', actorId: ADMIN.id, actorEmail: ADMIN.email, action: 'batch.submit', targetType: 'batch', targetId: 'bat-1', detailJson: '{}', at: at(-2) }
];
for (let i = 0; i < 40; i++) AUDIT.push({ id: `g${i}`, service: ['organizer-svc', 'user-svc', 'event-svc', 'order-svc'][i % 4], actorId: ADMIN.id, actorEmail: ADMIN.email, action: 'seed', targetType: 'event', targetId: `ev-${i}`, detailJson: '{}', at: at(-((i * 5) % 14), 12) });
const LEDGER = Array.from({ length: 75 }, (_, i) => ({
	transactionId: `tx-${i + 1}`, kind: ['penjualan tiket', 'biaya layanan', 'penarikan'][i % 3], reference: `ord-${i + 1}`, account: 'saldo penyelenggara',
	amount: m((i % 3 === 0 ? 1 : -1) * (i % 3 === 2 ? 2_000_000 : 350_000 + i * 10_000)), createdAt: at(-i)
}));

// ---------------------------------------------------------------- router
type Q = URLSearchParams;
type Ctx = { role: DevRole; body: Record<string, unknown> };
type H = (p: string[], q: Q, c: Ctx) => unknown;
const PARTNERS = [
	{ id: 'pt-1', name: 'Bank Nusantara', logoMediaId: 'img-logo', websiteUrl: 'https://example.com' },
	{ id: 'pt-2', name: 'Kopi Senja', logoMediaId: 'img-p2', websiteUrl: '' },
	{ id: 'pt-3', name: 'Radio Kota', logoMediaId: 'img-p3', websiteUrl: 'https://example.com' }
];
const E404 = () => new ApiError(404, 5, 'Data contoh tidak ditemukan');
const sortSoon = (a: GolanEvent, b: GolanEvent) => Date.parse(a.startsAt) - Date.parse(b.startsAt);

const routes: [string, RegExp, H][] = [
	// public
	['GET', /^\/api\/public\/v1\/events$/, (_, q) => {
		const city = q.get('city');
		const all = published().filter((e) => !city || e.venue?.city === city).sort(sortSoon);
		const size = Number(q.get('pageSize') ?? 24);
		const from = Number(q.get('pageToken') ?? 0);
		const events = all.slice(from, from + size);
		return { events, nextPageToken: from + size < all.length ? String(from + size) : '' };
	}],
	['GET', /^\/api\/public\/v1\/events\/([^/]+)$/, ([ref]) => { const e = findEvent(ref); if (!e) throw E404(); return { event: e }; }],
	['GET', /^\/api\/public\/v1\/events\/([^/]+)\/similar$/, ([ref]) => ({ hits: published().filter((e) => e.id !== ref && e.slug !== ref).slice(0, 4).map(hit) })],
	['GET', /^\/api\/public\/v1\/recommendations$/, () => ({ hits: published().slice(2, 6).map(hit) })],
	['GET', /^\/api\/public\/v1\/organizations\/([^/]+)$/, ([id]) => { const o = ORGS.find((x) => x.id === id); if (!o) throw E404(); return { organization: o }; }],
	['GET', /^\/api\/public\/v1\/availability$/, (_, q) => ({ tiers: q.getAll('tier_ids').map((tierId) => ({ tierId, remaining: LEFT[tierId] ?? 100 })) })],
	['GET', /^\/api\/public\/v1\/partners$/, () => ({ partners: PARTNERS })],
	['POST', /^\/api\/v1\/admin\/partners$/, (_, __, c) => { const p = { id: 'pt-' + (PARTNERS.length + 1) + Date.now() % 1000, name: String(c.body.name), logoMediaId: String(c.body.logoMediaId), websiteUrl: String(c.body.websiteUrl) }; PARTNERS.push(p); return { partner: p }; }],
	['PATCH', /^\/api\/v1\/admin\/partners\/([^/]+)$/, ([id], _, c) => { const p = PARTNERS.find((x) => x.id === id); if (!p) throw E404(); Object.assign(p, { name: c.body.name, logoMediaId: c.body.logoMediaId, websiteUrl: c.body.websiteUrl }); return { partner: p }; }],
	['DELETE', /^\/api\/v1\/admin\/partners\/([^/]+)$/, ([id]) => { const i = PARTNERS.findIndex((x) => x.id === id); if (i >= 0) PARTNERS.splice(i, 1); return {}; }],
	['GET', /^\/api\/public\/v1\/media\/([^/]+)$/, ([id]) => ({ media: { id, status: 'STATUS_READY', purpose: 'cover', urls: placeholder(id) } })],
	['GET', /^\/api\/public\/v1\/search\/events$/, (_, q) => {
		const term = (q.get('q') ?? '').toLowerCase();
		let list = published().filter((e) =>
			(!term || `${e.title} ${e.summary} ${e.venue?.city} ${e.category}`.toLowerCase().includes(term)) &&
			(!q.get('category') || e.category === q.get('category')) && (!q.get('city') || e.venue?.city === q.get('city')) &&
			(!q.get('organizationId') || e.organizationId === q.get('organizationId')) && (q.get('freeOnly') !== 'true' || minPrice(e)?.idr === '0')
		);
		list = q.get('sort') === 'SORT_CHEAPEST' ? list.sort((a, b) => Number(minPrice(a)?.idr) - Number(minPrice(b)?.idr)) : list.sort(sortSoon);
		const size = Number(q.get('pageSize') ?? 20), page = Number(q.get('page') ?? 1);
		return {
			hits: list.slice((page - 1) * size, page * size).map(hit), total: String(list.length), page, totalPages: Math.max(1, Math.ceil(list.length / size)),
			categories: facet(published().map((e) => e.category)), cities: facet(published().map((e) => e.venue?.city ?? ''))
		};
	}],
	// signed in
	['GET', /^\/api\/v1\/saved-events$/, (_, q) => ({ events: EVENTS.filter((e) => SAVED.has(e.id) && e.status === 'EVENT_STATUS_PUBLISHED' && (!q.get('eventId') || e.id === q.get('eventId'))) })],
	['PUT', /^\/api\/v1\/saved-events\/([^/]+)$/, ([id]) => { SAVED.add(id); return {}; }],
	['DELETE', /^\/api\/v1\/saved-events\/([^/]+)$/, ([id]) => { SAVED.delete(id); return {}; }],
	['GET', /^\/api\/v1\/me$/, (_, __, c) => ({ user: meOf(c.role) })],
	['POST', /^\/api\/v1\/me\/onboarding$/, (_, __, c) => { Object.assign(NEWBIE, { name: c.body.displayName, onboarded: true, birthDate: c.body.birthDate, gender: c.body.gender, country: c.body.country, city: c.body.city }); return { user: NEWBIE }; }],
	['DELETE', /^\/api\/v1\/me$/, () => ({})],
	['PATCH', /^\/api\/v1\/me\/profile$/, (_, __, c) => { const u = meOf(c.role); Object.assign(u, { name: c.body.displayName || u.name, avatarMediaId: c.body.avatarMediaId, bannerMediaId: c.body.bannerMediaId }); return { user: u }; }],
	['POST', /^\/api\/v1\/me\/phone:send$/, () => ({ retryAfterSeconds: 60 })],
	['POST', /^\/api\/v1\/me\/phone:confirm$/, (_, __, c) => { if (c.body.code !== '123456') throw new ApiError(400, 3, 'Kode itu belum benar'); Object.assign(ME, { phone: '+6281****890', phoneVerified: true }); return { user: ME }; }],
	['GET', /^\/api\/public\/v1\/setup$/, () => ({ needed: setupNeeded })],
	['POST', /^\/api\/v1\/setup\/claim$/, (_, __, c) => { if (c.body.setupCode !== 'SETUP123') throw new ApiError(400, 3, 'Kode penyiapan itu belum benar'); setupNeeded = false; return { user: ADMIN }; }],
	['GET', /^\/api\/v1\/me\/tickets$/, (_, q) => { const { rows, nextPageToken } = slice(TICKETS.filter((t) => t.status !== 'TICKET_STATUS_TRANSFER_PENDING'), q); return { tickets: rows, nextPageToken }; }],
	['GET', /^\/api\/v1\/me\/transfers$/, () => ({ tickets: [{ ...tk(5, EVENTS[0], 'Reguler', 'TICKET_STATUS_TRANSFER_PENDING'), holderName: 'Rafi Ahmad' }] })],
	['GET', /^\/api\/v1\/me\/orders$/, (_, q) => { const { rows, nextPageToken } = slice([...ORDERS.values()].map(withCharge).reverse(), q); return { orders: rows, nextPageToken }; }],
	['GET', /^\/api\/v1\/me\/organizations$/, () => ({ organizations: ORGS.slice(0, 2), roles: MY_ROLES })],
	['GET', /^\/api\/v1\/orders\/([^/]+)$/, ([id]) => { const o = ORDERS.get(id); if (!o) throw E404(); return { order: withCharge(o), serverTime: new Date().toISOString() }; }],
	['POST', /^\/api\/v1\/orders$/, (_, __, c) => {
		const e = EVENTS.find((x) => x.tiers.some((t) => t.id === c.body.tierId)) ?? EVENTS[0];
		const t = e.tiers.find((x) => x.id === c.body.tierId) ?? e.tiers[0];
		const id = `ord-${++orderSeq}`;
		const o = orderOf(0, e, t.name, Number(c.body.quantity) || 1, Number(t.price?.idr ?? 0), 'ORDER_STATUS_PENDING_PAYMENT', 0);
		ORDERS.set(id, { ...o, id, tierId: t.id, expiresAt: new Date(Date.now() + 15 * 60_000).toISOString() });
		return { order: ORDERS.get(id) };
	}],
	['POST', /^\/api\/v1\/orders\/([^/]+)\/cancel$/, ([id]) => { const o = ORDERS.get(id); if (o) ORDERS.set(id, { ...o, status: 'ORDER_STATUS_CANCELLED' }); return {}; }],
	['GET', /^\/api\/v1\/tickets\/([^/]+)$/, ([id]) => {
		const t = TICKETS.find((x) => x.id === id); if (!t) throw E404();
		return { ticket: t, qrKey: 'AAECAwQFBgcICQoLDA0ODxAREhMUFRYXGBkaGxwdHh8=', serverTime: new Date().toISOString() };
	}],
	['POST', /^\/api\/v1\/tickets\/[^/]+(\/transfer|\/transfer\/cancel|\/accept)$/, () => ({})],
	['GET', /^\/api\/v1\/events\/([^/]+)\/queue$/, ([id]) => ({ status: queue(id) })],
	['POST', /^\/api\/v1\/events\/([^/]+)\/queue$/, ([id]) => { joined.set(id, Date.now()); return {}; }],
	['POST', /^\/api\/v1\/media\/uploads$/, () => ({ media: { id: 'media-new', status: 'STATUS_PENDING', purpose: 'cover' }, uploadUrl: 'mock:none' })],
	['DELETE', /^\/api\/v1\/media\/([^/]+)$/, () => ({})],
	['POST', /^\/api\/v1\/media\/([^/]+):complete$/, ([id]) => ({ media: { id, status: 'STATUS_SCANNING', purpose: 'cover' } })],
	// organizer
	['POST', /^\/api\/v1\/organizations$/, () => ({ organization: ORGS[1] })],
	['GET', /^\/api\/v1\/organizations\/([^/]+)\/members$/, () => ({ members: MEMBERS })],
	['POST', /^\/api\/v1\/organizations\/[^/]+\/members$/, () => ({})],
	['DELETE', /^\/api\/v1\/organizations\/[^/]+\/members\/[^/]+$/, () => ({})],
	['GET', /^\/api\/v1\/organizations\/([^/]+)\/events$/, ([id], q) => { const r = slice(EVENTS.filter((e) => e.organizationId === id), q); return { events: r.rows, nextPageToken: r.nextPageToken }; }],
	['POST', /^\/api\/v1\/organizations\/([^/]+)\/events$/, () => ({ event: EVENTS[6] })],
	['GET', /^\/api\/v1\/organizations\/[^/]+\/balance$/, () => ({ pending: m(4_300_000), available: m(12_450_000), paidOut: m(33_000_000) })],
	['GET', /^\/api\/v1\/organizations\/[^/]+\/payout-account$/, () => ({ account: { bankCode: 'BCA', accountHolder: 'Senandika Musik', accountNumberLast4: '4821' } })],
	['POST', /^\/api\/v1\/organizations\/[^/]+\/(kyc|payout-account|withdrawals)$/, () => ({})],
	['POST', /^\/api\/v1\/organizations\/[^/]+\/withdrawals\/[^/]+:cancel$/, () => ({})],
	['PUT', /^\/api\/v1\/organizations\/[^/]+\/payout-account$/, () => ({})],
	['GET', /^\/api\/v1\/organizations\/[^/]+\/payouts$/, () => ({
		policy: POLICY, nextCutoffAt: at(6, 17), nextPayoutDate: at(7, 10).slice(0, 10), available: m(12_450_000), reserved: m(4_300_000), withdrawable: m(8_150_000),
		withdrawals: [
			{ id: 'w1', organizationId: 'org-1', amount: m(5_000_000), status: 'WITHDRAWAL_STATUS_REQUESTED', createdAt: at(-1) },
			{ id: 'w2', organizationId: 'org-1', amount: m(2_000_000), status: 'WITHDRAWAL_STATUS_PAID', batchId: 'bat-2', createdAt: at(-40) },
			{ id: 'w3', organizationId: 'org-1', amount: m(1_000_000), status: 'WITHDRAWAL_STATUS_FAILED', failureReason: 'Rekening ditolak bank', createdAt: at(-60) }
		]
	})],
	['GET', /^\/api\/v1\/organizations\/[^/]+\/ledger$/, (_, q) => { const { rows, nextPageToken } = slice(LEDGER, q); return { entries: rows, nextPageToken }; }],
	['GET', /^\/api\/v1\/events\/([^/]+)\/orders$/, ([id]) => ({
		orders: salesOrders(Number(id.replace(/\D/g, '')) || 1), ticketsSold: 412, gross: m(144_200_000 - (Number(id.replace(/\D/g, '')) || 1) * 9_000_000), nextPageToken: ''
	})],
	['GET', /^\/api\/v1\/events\/[^/]+\/promos$/, () => ({ promos: [{ id: 'p1', code: 'HEMAT10', percentBps: 1000, maxUses: 100, used: 37 }, { id: 'p2', code: 'KAWAN', percentBps: 0, amountOff: m(25_000), maxUses: 50, used: 50 }] })],
	['GET', /^\/api\/v1\/events\/[^/]+\/checkin\/stats$/, (): CheckinStats => ({
		tickets: '412', checkedIn: '188', rejected: '6', tiers: [{ tierName: 'Reguler', tickets: '350', checkedIn: '160' }, { tierName: 'VIP', tickets: '62', checkedIn: '28' }],
		recent: [{ result: 'SCAN_RESULT_ADMITTED', holderName: 'Dewi Lestari', tierName: 'Reguler', at: new Date().toISOString() }, { result: 'SCAN_RESULT_ALREADY_USED', holderName: 'Rafi Ahmad', tierName: 'VIP', at: new Date(Date.now() - 60_000).toISOString() }],
		realtimeToken: '', realtimeSubscriptionToken: '', realtimeChannel: '', serverTime: new Date().toISOString()
	})],
	['POST', /^\/api\/v1\/events\/[^/]+\/checkin\/scan$/, () => ({ result: 'SCAN_RESULT_ADMITTED', ticket: { ticketId: TICKETS[0].id, holderName: ME.name, tierName: 'Reguler', code: 'GLN-7F3K' } })],
	['GET', /^\/api\/v1\/events\/[^/]+\/checkin\/attendees$/, (_, q) => {
		const names = ['Dewi Lestari', 'Rafi Ahmad', 'Sari Wulandari', 'Bagas Pratama', 'Putri Maharani', 'Dimas Aji', 'Nadia Kusuma'];
		const all = Array.from({ length: 83 }, (_, i) => ({ ticketId: uuid(300 + i), holderName: names[i % 7], tierName: i % 4 ? 'Reguler' : 'VIP', code: `GLN-${1000 + i * 7}`, checkedInAt: i % 3 === 0 ? at(0) : undefined }));
		const s = (q.get('query') ?? '').toLowerCase(), f = q.get('checkedIn') ?? '';
		const hit = all.filter((a) => (!s || a.holderName.toLowerCase().includes(s) || a.code.toLowerCase().includes(s)) && (f !== 'in' || a.checkedInAt) && (f !== 'out' || !a.checkedInAt));
		const r = slice(hit, q);
		return { attendees: r.rows, nextPageToken: r.nextPageToken, total: String(all.length), checkedIn: String(all.filter((a) => a.checkedInAt).length) };
	}],
	['GET', /^\/api\/v1\/events\/[^/]+\/checkin\/manifest$/, () => ({
		tickets: Array.from({ length: 14 }, (_, i) => ({ ticketId: uuid(300 + i), holderName: ['Dewi Lestari', 'Rafi Ahmad', 'Sari Wulandari', 'Bagas Pratama', 'Putri Maharani', 'Dimas Aji', 'Nadia Kusuma'][i % 7], tierName: i % 4 ? 'Reguler' : 'VIP', code: `GLN-${1000 + i * 7}`, checkedInAt: i % 3 === 0 ? at(0) : undefined, qrKey: 'AAECAwQ=' }))
	})],
	['POST', /^\/api\/v1\/events\/[^/]+(:publish|:cancel|\/promos|\/tiers)$/, () => ({})],
	['PUT', /^\/api\/v1\/events\/[^/]+\/tiers$/, () => ({})],
	['DELETE', /^\/api\/v1\/events\/[^/]+\/tiers\/[^/]+$/, () => ({})],
	['PATCH', /^\/api\/v1\/organizations\/([^/]+)$/, ([id], _, c) => {
		const o = ORGS.find((x) => x.id === id);
		if (!o) throw E404();
		Object.assign(o, { name: c.body.name, description: c.body.description, logoMediaId: c.body.logoMediaId, bannerMediaId: c.body.bannerMediaId, topics: c.body.topics });
		return { organization: o };
	}],
	['PATCH', /^\/api\/v1\/events\/[^/]+$/, () => ({})],
	// admin
	['GET', /^\/api\/v1\/admin\/organizations$/, (_, q) => { const t = (q.get('query') ?? '').toLowerCase(); const r = slice(ORGS.filter((o) => !t || [o.name, o.slug, o.city].some((v) => v?.toLowerCase().includes(t))), q); return { organizations: r.rows, nextPageToken: r.nextPageToken }; }],
	['GET', /^\/api\/v1\/admin\/kyc$/, () => ({ submissions: [{ organizationId: 'org-2', organizationName: ORGS[1].name, legalName: 'CV Kopi Nusantara Kolektif', documentMediaId: 'doc-1', submittedAt: at(-1), organization: ORGS[1] }] })],
	['GET', /^\/api\/v1\/admin\/users$/, (_, q) => {
		const term = (q.get('query') ?? '').toLowerCase();
		const { rows, nextPageToken } = slice(USERS().filter((u) => !term || u.email.toLowerCase().includes(term) || u.name.toLowerCase().includes(term)), q);
		return { users: rows, nextPageToken };
	}],
	['GET', /^\/api\/v1\/admin\/users\/[^/]+\/organizations$/, () => ({ organizations: ORGS.slice(0, 2), roles: ['ROLE_OWNER', 'ROLE_FINANCE'] })],
	['GET', /^\/api\/v1\/admin\/users\/([^/]+)$/, ([id]) => { const u = USERS().find((x) => x.id === id); if (!u) throw new ApiError(404, 5, 'user not found'); return { user: u }; }],
	['GET', /^\/api\/v1\/admin\/roles$/, () => ({ roles: ROLES.map(roleView), catalog: CATALOG })],
	['PUT', /^\/api\/v1\/admin\/roles\/([^/]+)$/, ([id], _, c) => {
		if (id === 'super_admin') throw new ApiError(400, 9, 'super_admin cannot be edited: it always may do everything');
		if (!/^[a-z][a-z0-9_]{1,31}$/.test(id)) throw new ApiError(400, 3, 'role id: 2-32 chars, lowercase letters, digits or _, starting with a letter');
		const next: MockRole = { id, name: String(c.body.name ?? '').trim(), description: String(c.body.description ?? ''), system: false, permissions: (c.body.permissions as string[]) ?? [] };
		if (!next.name) throw new ApiError(400, 3, 'name is required (max 60 chars)');
		const i = ROLES.findIndex((r) => r.id === id);
		if (i >= 0) ROLES[i] = { ...next, system: ROLES[i].system };
		else ROLES.push(next);
		return { role: roleView(ROLES.find((r) => r.id === id)!) };
	}],
	['DELETE', /^\/api\/v1\/admin\/roles\/([^/]+)$/, ([id]) => {
		const r = ROLES.find((x) => x.id === id);
		if (!r) throw new ApiError(404, 5, 'role not found');
		if (r.system) throw new ApiError(400, 9, 'built-in roles cannot be deleted');
		if (roleView(r).members) throw new ApiError(400, 9, 'this role still has members: remove it from them first');
		ROLES.splice(ROLES.indexOf(r), 1);
		return {};
	}],
	['PUT', /^\/api\/v1\/admin\/users\/([^/]+)\/roles$/, ([id], _, c) => {
		const want = ((c.body.roles as string[]) ?? []).filter((r) => r !== 'user');
		const bad = want.find((r) => !ROLES.some((x) => x.id === r));
		if (bad) throw new ApiError(400, 3, `unknown role "${bad}"`);
		const others = [...HELD].some(([u, v]) => u !== id && v.includes('super_admin'));
		if ((HELD.get(id) ?? []).includes('super_admin') && !want.includes('super_admin') && !others) throw new ApiError(400, 9, 'there must always be at least one super admin');
		HELD.set(id, want);
		return { user: USERS().find((u) => u.id === id) };
	}],
	['POST', /^\/api\/v1\/admin\/organizations\/[^/]+\/kyc:review$/, () => ({})],
	['GET', /^\/api\/v1\/admin\/audit-log$/, (_, q) => {
		const { rows, nextPageToken } = slice(AUDIT.filter((a) => (!q.get('service') || a.service === q.get('service')) && (!q.get('targetId') || a.targetId === q.get('targetId'))), q);
		return { entries: rows, nextPageToken };
	}],
	['GET', /^\/api\/v1\/admin\/platform-fee$/, () => {
		const by = ADMIN.id;
		const fees = [
			{ id: 'fee-3', bps: 700, flat: m(2500), effectiveFrom: at(20, 0), updatedAt: at(-1), updatedBy: by },
			{ id: 'fee-2', bps: 500, flat: m(2500), effectiveFrom: at(-20), updatedAt: at(-21), updatedBy: by },
			{ id: 'fee-1', bps: 400, flat: m(0), effectiveFrom: at(-200), updatedAt: at(-200), updatedBy: 'migration' }
		];
		return { fee: fees[1], fees };
	}],
	['PUT', /^\/api\/v1\/admin\/platform-fee$/, () => ({})],
	['DELETE', /^\/api\/v1\/admin\/platform-fee\/[^/]+$/, () => ({})],
	['GET', /^\/api\/v1\/admin\/finance\/summary$/, (_, q) => {
		const days = Number(q.get('days') ?? 30);
		const series = Array.from({ length: days }, (_, i) => {
			const d = new Date(Date.now() - (days - 1 - i) * 864e5 + 7 * 36e5);
			const orders = (i * 7 + 3) % 11 + (i % 7 === 5 ? 9 : 0);
			const gross = orders * 185_000;
			return { date: d.toISOString().slice(0, 10), gross: m(gross), platformFee: m(Math.round(gross * 0.05) + orders * 2500), orders: String(orders) };
		});
		const sum = (f: (x: (typeof series)[number]) => number) => series.reduce((a, x) => a + f(x), 0);
		const gross = sum((x) => Number(x.gross.idr)), fee = sum((x) => Number(x.platformFee.idr)), orders = sum((x) => Number(x.orders));
		const totals = (k: number) => ({ gross: m(Math.round(gross * k)), platformFee: m(Math.round(fee * k)), orders: String(Math.round(orders * k)), tickets: String(Math.round(orders * 2.3 * k)), refunded: m(Math.round(gross * 0.03 * k)), refunds: String(Math.round(orders * 0.03 * k)), unpaid: String(Math.round(orders * 0.4 * k)) });
		return {
			days, totals: totals(1), previous: totals(0.85), series, lifetimeFee: m(fee * 6),
			topEvents: [['Senandika Malam', 0.42], ['Jazz di Taman Kota', 0.3], ['Konferensi Pengembang', 0.18]].map(([name, k], i) => ({ id: 'ev-' + i, name, gross: m(Math.round(gross * Number(k))), platformFee: m(Math.round(fee * Number(k))), tickets: String(Math.round(orders * Number(k) * 2.3)) })),
			topOrganizations: ORGS.map((o, i) => ({ id: o.id, name: '', gross: m(Math.round(gross * [0.6, 0.25, 0.15][i])), platformFee: m(Math.round(fee * [0.6, 0.25, 0.15][i])), tickets: '10' }))
		};
	}],
	['GET', /^\/api\/v1\/admin\/events\/hidden$/, () => ({ events: EVENTS.filter((e) => e.status === 'EVENT_STATUS_HIDDEN') })],
	['POST', /^\/api\/v1\/admin\/events\/[^/]+:moderate$/, () => ({})],
	['GET', /^\/api\/v1\/admin\/payout-policies$/, () => ({ defaultPolicy: POLICY, overrides: [{ ...POLICY, organizationId: 'org-3', payoutDayOfMonth: 10 }] })],
	['PUT', /^\/api\/v1\/admin\/payout-policies$/, () => ({})],
	['DELETE', /^\/api\/v1\/admin\/payout-policies\/[^/]+$/, () => ({})],
	['GET', /^\/api\/v1\/admin\/payout-batches$/, () => ({ batches: BATCHES, nextPageToken: '' })],
	['POST', /^\/api\/v1\/admin\/payout-batches\/[^/]+:(submit|approve|reject|resolve)$/, () => ({})]
];

export async function mockApi(event: RequestEvent, path: string, init: { method?: string; body?: unknown }): Promise<unknown> {
	const role = devRole(event);
	const url = new URL(path, 'http://mock');
	const method = init.method ?? 'GET';
	if (!url.pathname.startsWith('/api/public/') && role === 'tamu') throw new ApiError(401, 16, 'Silakan masuk dulu');
	if (url.pathname.startsWith('/api/v1/admin/') && role !== 'admin') throw new ApiError(403, 7, 'Hanya untuk admin');
	for (const [mth, re, h] of routes) {
		if (mth !== method) continue;
		const hit = re.exec(url.pathname);
		if (hit) return structuredClone(await h(hit.slice(1).map(decodeURIComponent), url.searchParams, { role, body: (init.body ?? {}) as Record<string, unknown> }));
	}
	throw new ApiError(404, 5, `Mode dev: ${method} ${url.pathname} belum punya data contoh`);
}

/** Every page, with a sample address, for the /dev index. */
export const devPages = (): { group: string; label: string; href: string; needs?: DevRole }[] => [
	{ group: 'Publik', label: 'Beranda', href: '/' },
	{ group: 'Publik', label: 'Beranda, filter kota', href: '/?kota=Jakarta' },
	{ group: 'Publik', label: 'Beranda, kota tanpa acara', href: '/?kota=Palembang' },
	{ group: 'Publik', label: 'Cari acara', href: '/cari' },
	{ group: 'Publik', label: 'Cari: musik', href: '/cari?kategori=Musik' },
	{ group: 'Publik', label: 'Cari: tidak ada hasil', href: '/cari?q=zzzz' },
	{ group: 'Publik', label: 'Detail acara (ruang tunggu, hampir habis)', href: '/acara/senandika-malam' },
	{ group: 'Publik', label: 'Detail acara (biasa)', href: '/acara/jazz-taman-kota' },
	{ group: 'Publik', label: 'Detail acara (sold out)', href: '/acara/konferensi-pengembang' },
	{ group: 'Publik', label: 'Detail acara (penjualan belum dibuka)', href: '/acara/pesta-rakyat' },
	{ group: 'Publik', label: 'Profil penyelenggara', href: '/o/org-1' },
	{ group: 'Publik', label: 'Penyiapan super admin (kode SETUP123)', href: '/siapkan' },
	{ group: 'Pembeli', label: 'Keranjang', href: '/keranjang', needs: 'pengguna' },
	{ group: 'Pembeli', label: 'Onboarding (masuk sebagai Akun baru)', href: '/mulai', needs: 'baru' },
	{ group: 'Pembeli', label: 'Dasbor', href: '/dasbor', needs: 'pengguna' },
	{ group: 'Pembeli', label: 'Profil (kode WA 123456)', href: '/profil', needs: 'pengguna' },
	{ group: 'Publik', label: 'Tentang', href: '/tentang' },
	{ group: 'Publik', label: 'Bantuan', href: '/bantuan' },
	{ group: 'Publik', label: 'Syarat layanan', href: '/syarat' },
	{ group: 'Publik', label: 'Kebijakan privasi', href: '/privasi' },
	{ group: 'Publik', label: 'Halaman tidak ada (404)', href: '/tidak-ada' },
	{ group: 'Pembeli', label: 'Ruang tunggu', href: '/acara/senandika-malam/antre', needs: 'pengguna' },
	{ group: 'Pembeli', label: 'Tiket saya', href: '/tiket', needs: 'pengguna' },
	{ group: 'Pembeli', label: 'Satu tiket (QR berputar)', href: `/tiket/${uuid(101)}`, needs: 'pengguna' },
	{ group: 'Pembeli', label: 'Pesanan saya', href: '/pesanan', needs: 'pengguna' },
	{ group: 'Pembeli', label: 'Pesanan lunas', href: '/pesanan/ord-1', needs: 'pengguna' },
	{ group: 'Pembeli', label: 'Pesanan menunggu pembayaran', href: '/pesanan/ord-5', needs: 'pengguna' },
	{ group: 'Penyelenggara', label: 'Daftar organisasi', href: '/penyelenggara', needs: 'penyelenggara' },
	{ group: 'Penyelenggara', label: 'Ringkasan organisasi', href: '/penyelenggara/org-1', needs: 'penyelenggara' },
	{ group: 'Penyelenggara', label: 'Pengaturan organisasi', href: '/penyelenggara/org-1/pengaturan', needs: 'penyelenggara' },
	{ group: 'Penyelenggara', label: 'Keuangan', href: '/penyelenggara/org-1/keuangan', needs: 'penyelenggara' },
	{ group: 'Penyelenggara', label: 'Mutasi', href: '/penyelenggara/org-1/mutasi', needs: 'penyelenggara' },
	{ group: 'Penyelenggara', label: 'Tim', href: '/penyelenggara/org-1/tim', needs: 'penyelenggara' },
	{ group: 'Penyelenggara', label: 'Acara baru', href: '/penyelenggara/org-1/acara/baru', needs: 'penyelenggara' },
	{ group: 'Penyelenggara', label: 'Kelola acara', href: '/penyelenggara/org-1/acara/ev-1', needs: 'penyelenggara' },
	{ group: 'Penyelenggara', label: 'Daftar peserta', href: '/penyelenggara/org-1/acara/ev-1/peserta', needs: 'penyelenggara' },
	{ group: 'Penyelenggara', label: 'Check-in', href: '/penyelenggara/org-1/acara/ev-1/checkin', needs: 'penyelenggara' },
	{ group: 'Admin', label: 'Dasbor admin', href: '/admin', needs: 'admin' },
	{ group: 'Admin', label: 'Verifikasi', href: '/admin/verifikasi', needs: 'admin' },
	{ group: 'Admin', label: 'Pengguna', href: '/admin/pengguna', needs: 'admin' },
	{ group: 'Admin', label: 'Detail pengguna', href: `/admin/pengguna/${uuid(1)}`, needs: 'admin' },
	{ group: 'Admin', label: 'Moderasi', href: '/admin/moderasi', needs: 'admin' },
	{ group: 'Admin', label: 'Pencairan', href: '/admin/payout', needs: 'admin' },
	{ group: 'Admin', label: 'Biaya platform', href: '/admin/biaya-platform', needs: 'admin' },
	{ group: 'Admin', label: 'Log audit', href: '/admin/audit', needs: 'admin' },
	{ group: 'Admin', label: 'Peran dan izin', href: '/admin/peran', needs: 'admin' }
];

export const _types = null as unknown as { a: Order; b: Ticket };
