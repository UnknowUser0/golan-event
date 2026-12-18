// JSON shapes produced by Envoy's gRPC-JSON transcoder (proto3 JSON:
// camelCase fields, int64 as string, enums as names, timestamps as RFC 3339).

export type Money = { idr: string };

export type Venue = {
	name?: string;
	address?: string;
	city?: string;
	latitude?: number;
	longitude?: number;
	onlineUrl?: string;
};

export type Tier = {
	id: string;
	eventId: string;
	name: string;
	description: string;
	price?: Money;
	quota: number;
	saleStartsAt?: string;
	saleEndsAt?: string;
	perAccountLimit: number;
	sortOrder: number;
	/** 0 or missing: every day of the event; N: day N only. */
	day?: number;
};

export type EventStatus = 'EVENT_STATUS_DRAFT' | 'EVENT_STATUS_PUBLISHED' | 'EVENT_STATUS_CANCELLED' | 'EVENT_STATUS_HIDDEN';

export type GolanEvent = {
	id: string;
	organizationId: string;
	slug: string;
	title: string;
	summary: string;
	description: string;
	category: string;
	startsAt: string;
	endsAt: string;
	timezone: string;
	venue?: Venue;
	coverMediaId: string;
	status: EventStatus;
	tiers: Tier[];
	waitingRoom: boolean;
	/** With waitingRoom: the line is drawn at random instead of first come, first served. */
	lottery?: boolean;
	rundown?: { startsAt: string; endsAt: string; title: string; description: string }[];
	speakers?: { name: string; title: string; bio: string; photoMediaId: string }[];
	/** Set by a super admin when the event is hidden. */
	moderationReason?: string;
};

export type Role = 'ROLE_OWNER' | 'ROLE_STAFF_CHECKIN' | 'ROLE_FINANCE';
export type KycStatus = 'KYC_STATUS_NOT_SUBMITTED' | 'KYC_STATUS_PENDING' | 'KYC_STATUS_APPROVED' | 'KYC_STATUS_REJECTED';

export type Organization = {
	id: string;
	slug: string;
	name: string;
	description: string;
	logoMediaId: string;
	bannerMediaId?: string;
	topics?: string[];
	kycStatus: KycStatus;
	orgType?: string;
	country?: string;
	city?: string;
	address?: string;
	postalCode?: string;
	contactEmail?: string;
	contactPhone?: string;
	picName?: string;
	foundedOn?: string;
};

export type Member = { userId: string; email: string; name: string; role: Role };

export type Media = {
	id: string;
	status: string;
	purpose: string;
	urls?: Record<string, string>;
};

export type User = {
	id: string;
	email: string;
	name: string;
	picture: string;
	roles: string[];
	/** What the roles allow on the platform, e.g. "payout.manage". */
	permissions?: string[];
	onboarded?: boolean;
	avatarMediaId?: string;
	bannerMediaId?: string;
	/** What was entered at onboarding (only on your own profile). */
	birthDate?: string;
	gender?: string;
	country?: string;
	city?: string;
	/** Masked; only set once verified. */
	phone?: string;
	phoneVerified?: boolean;
	emailVerified?: boolean;
	createdAt?: string;
};

export type OrderStatus =
	| 'ORDER_STATUS_PENDING_PAYMENT'
	| 'ORDER_STATUS_ISSUED'
	| 'ORDER_STATUS_EXPIRED'
	| 'ORDER_STATUS_CANCELLED'
	| 'ORDER_STATUS_REFUND_PENDING'
	| 'ORDER_STATUS_REFUNDED';

export type Charge = { orderId: string; status: string; amount?: Money; qrString: string; qrUrl: string; expiresAt?: string };

export type Order = {
	id: string;
	eventId: string;
	organizationId: string;
	tierId: string;
	eventTitle: string;
	tierName: string;
	quantity: number;
	unitPrice?: Money;
	discount?: Money;
	total?: Money;
	platformFee?: Money;
	status: OrderStatus;
	promoCode: string;
	expiresAt?: string;
	createdAt: string;
	paidAt?: string;
	charge?: Charge;
	buyerEmail: string;
	buyerName: string;
};

export type TicketStatus = 'TICKET_STATUS_VALID' | 'TICKET_STATUS_USED' | 'TICKET_STATUS_VOID' | 'TICKET_STATUS_TRANSFER_PENDING';

export type Ticket = {
	id: string;
	orderId: string;
	eventId: string;
	eventTitle: string;
	tierName: string;
	holderName: string;
	status: TicketStatus;
	eventStartsAt: string;
	eventEndsAt: string;
	code: string;
	transferToEmail: string;
};

export type Promo = {
	id: string;
	code: string;
	percentBps: number;
	amountOff?: Money;
	maxUses: number;
	used: number;
	startsAt?: string;
	endsAt?: string;
};

export type QueueState =
	| 'QUEUE_STATE_NOT_JOINED'
	| 'QUEUE_STATE_WAITING_FOR_OPEN'
	| 'QUEUE_STATE_WAITING'
	| 'QUEUE_STATE_ADMITTED'
	| 'QUEUE_STATE_EXPIRED';

export type QueueStatus = {
	state: QueueState;
	ahead?: string;
	total?: string;
	admitted?: string;
	position?: string;
	opensAt?: string;
	serverTime: string;
	admissionToken?: string;
	admissionExpiresAt?: string;
	realtimeToken?: string;
	realtimeChannel?: string;
};

export type ScanResult =
	| 'SCAN_RESULT_ADMITTED'
	| 'SCAN_RESULT_ALREADY_USED'
	| 'SCAN_RESULT_INVALID'
	| 'SCAN_RESULT_EXPIRED_QR'
	| 'SCAN_RESULT_WRONG_EVENT'
	| 'SCAN_RESULT_VOID'
	| 'SCAN_RESULT_TRANSFER_PENDING'
	| 'SCAN_RESULT_WRONG_DAY';

export type ScanResponse = {
	result: ScanResult;
	ticket?: { ticketId: string; holderName: string; tierName: string; code: string };
	firstCheckedInAt?: string;
};

export type CheckinStats = {
	tickets?: string;
	checkedIn?: string;
	rejected?: string;
	tiers?: { tierName: string; tickets?: string; checkedIn?: string }[];
	recent?: { result: ScanResult; holderName?: string; tierName?: string; deviceId?: string; at: string; offline?: boolean }[];
	realtimeToken: string;
	realtimeSubscriptionToken: string;
	realtimeChannel: string;
	serverTime: string;
};

/** One result from search-svc (a flattened, published event). */
export type EventHit = {
	id: string;
	slug: string;
	title: string;
	summary: string;
	category: string;
	city: string;
	venueName: string;
	startsAt: string;
	endsAt: string;
	timezone: string;
	coverMediaId: string;
	/** Absent while the event has no tiers on sale. */
	minPrice?: Money;
	online: boolean;
	waitingRoom: boolean;
	organizationId: string;
	distanceM: string;
};

export type FacetValue = { value: string; count: string };

export type SearchResponse = {
	hits?: EventHit[];
	total: string;
	categories?: FacetValue[];
	cities?: FacetValue[];
	page: number;
	totalPages: number;
};

export type PayoutPolicy = {
	organizationId?: string;
	payoutDayOfMonth: number;
	cutoffTime: string;
	timezone: string;
	holdDaysAfterEvent: number;
	minWithdrawalAmount?: Money;
	shiftToNextBusinessDay: boolean;
	updatedAt?: string;
	updatedBy?: string;
};

export type WithdrawalStatus =
	| 'WITHDRAWAL_STATUS_REQUESTED'
	| 'WITHDRAWAL_STATUS_BATCHED'
	| 'WITHDRAWAL_STATUS_PAID'
	| 'WITHDRAWAL_STATUS_FAILED'
	| 'WITHDRAWAL_STATUS_CANCELLED';

export type Withdrawal = {
	id: string;
	organizationId: string;
	amount?: Money;
	status: WithdrawalStatus;
	batchId?: string;
	failureReason?: string;
	createdAt: string;
};

export type BatchStatus =
	| 'BATCH_STATUS_PENDING_SUBMIT'
	| 'BATCH_STATUS_SUBMITTING'
	| 'BATCH_STATUS_SUBMIT_UNKNOWN'
	| 'BATCH_STATUS_AWAITING_APPROVAL'
	| 'BATCH_STATUS_APPROVED'
	| 'BATCH_STATUS_PROCESSING'
	| 'BATCH_STATUS_COMPLETED'
	| 'BATCH_STATUS_FAILED'
	| 'BATCH_STATUS_REJECTED';

export type Batch = {
	id: string;
	organizationId: string;
	period: string;
	amount?: Money;
	status: BatchStatus;
	referenceNo?: string;
	makerId?: string;
	approverId?: string;
	bankCode?: string;
	accountLast4?: string;
	error?: string;
	withdrawals?: number;
	createdAt: string;
	updatedAt?: string;
};

export type AuditEntry = {
	id: string;
	service: string;
	actorId: string;
	actorEmail?: string;
	action: string;
	targetType: string;
	targetId: string;
	detailJson: string;
	at: string;
};

export type Partner = { id: string; name: string; logoMediaId: string; websiteUrl?: string };
