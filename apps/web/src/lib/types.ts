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
};

export type EventStatus = 'EVENT_STATUS_DRAFT' | 'EVENT_STATUS_PUBLISHED' | 'EVENT_STATUS_CANCELLED';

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
};

export type Role = 'ROLE_OWNER' | 'ROLE_STAFF_CHECKIN' | 'ROLE_FINANCE';
export type KycStatus = 'KYC_STATUS_NOT_SUBMITTED' | 'KYC_STATUS_PENDING' | 'KYC_STATUS_APPROVED' | 'KYC_STATUS_REJECTED';

export type Organization = {
	id: string;
	slug: string;
	name: string;
	description: string;
	logoMediaId: string;
	kycStatus: KycStatus;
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
};
