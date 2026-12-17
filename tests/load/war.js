// War-ticket load test (spec §12): WAR_VUS buyers (default 50,000) rush one
// event whose WAR_QUOTA seats (default 1,000) sell through the waiting room.
// Passes only with zero overselling and the latency budgets below.
//
//   make war-test                    # full size; needs a machine that can hold it
//   make war-test WAR_VUS=500        # smoke run on a laptop
//
// It runs inside the compose network and speaks gRPC to the services with
// the identity header Envoy forwards after checking a Logto JWT: 50,000
// Google sign-ins can't be scripted, and Envoy is measured separately.
import grpc from 'k6/net/grpc';
import encoding from 'k6/encoding';
import { check, fail, sleep } from 'k6';
import { Counter, Trend } from 'k6/metrics';
import exec from 'k6/execution';

const VUS = Number(__ENV.WAR_VUS || 50000);
const QUOTA = Number(__ENV.WAR_QUOTA || 1000);
const OPEN_IN = Number(__ENV.WAR_OPEN_IN_SECONDS || 60);
const ADDR = {
	event: __ENV.EVENT_SVC_ADDR || 'event-svc:9000',
	org: __ENV.ORGANIZER_SVC_ADDR || 'organizer-svc:9000',
	queue: __ENV.QUEUE_SVC_ADDR || 'queue-svc:9000',
	order: __ENV.ORDER_SVC_ADDR || 'order-svc:9000'
};

const sold = new Counter('war_tickets_sold');
const soldOut = new Counter('war_sold_out');
const failed = new Counter('war_errors');
const waited = new Trend('war_queue_wait', true);

export const options = {
	scenarios: {
		war: {
			executor: 'per-vu-iterations',
			vus: VUS,
			iterations: 1,
			maxDuration: __ENV.WAR_MAX_DURATION || '20m'
		}
	},
	setupTimeout: '2m',
	thresholds: {
		// The whole point: never sell more than exists.
		war_tickets_sold: [`count<=${QUOTA}`],
		// Chaos runs (make war-chaos) expect errors while services are down;
		// overselling stays forbidden either way.
		war_errors: [__ENV.WAR_ALLOW_ERRORS ? 'count>=0' : 'count<1'],
		grpc_req_duration: ['p(95)<500', 'p(99)<1500'],
		// Per-call budgets, so a slow step is named in the report.
		'grpc_req_duration{name:/golan.queue.v1.QueueService/Join}': ['p(95)<500'],
		'grpc_req_duration{name:/golan.queue.v1.QueueService/GetStatus}': ['p(95)<300'],
		'grpc_req_duration{name:/golan.order.v1.OrderService/CreateOrder}': ['p(95)<800']
	}
};

const who = (sub) => ({
	metadata: {
		'x-jwt-payload': encoding.b64encode(JSON.stringify({ sub, email: `${sub}@load.golan.test`, email_verified: true, name: sub }), 'rawurl')
	},
	timeout: '10s'
});

// Message types come from war.pb, a small descriptor set `make gen` builds
// (no source info), not from server reflection: 50,000 buyers reflecting at
// once would load the services before the sale starts, and a big set per VU
// costs gigabytes of k6 memory. Two clients per VU, reused by setup too.
const client = () => {
	const c = new grpc.Client();
	c.loadProtoset('/scripts/war.pb');
	return c;
};
const clients = { queue: client(), order: client() };

function connect(c, addr) {
	c.connect(addr, { plaintext: true, timeout: '10s' });
	return c;
}

function ok(res, what) {
	if (res.status !== grpc.StatusOK) fail(`${what}: ${res.status} ${res.error && res.error.message}`);
	return res.message;
}

export function setup() {
	const owner = who('load-owner');
	const orgs = connect(clients.queue, ADDR.org);
	const events = connect(clients.order, ADDR.event);
	const slug = `load-${Date.now()}`;
	const org = ok(orgs.invoke('golan.organizer.v1.OrganizerService/CreateOrganization', { name: 'Load Test', slug }, owner), 'org').organization;
	const now = Date.now();
	const iso = (ms) => new Date(ms).toISOString();
	const ev = ok(
		events.invoke('golan.event.v1.EventService/CreateEvent', {
			organization_id: org.id,
			event: {
				title: 'Load War', summary: 'k6', category: 'music', timezone: 'Asia/Jakarta', waiting_room: true,
				starts_at: iso(now + 72 * 3600e3), ends_at: iso(now + 75 * 3600e3), venue: { name: 'GBK', city: 'Jakarta' }
			}
		}, owner), 'event').event;
	// A free tier: the test is about seats and the queue, not Midtrans.
	const tier = ok(
		events.invoke('golan.event.v1.EventService/UpsertTier', {
			event_id: ev.id,
			tier: { name: 'Festival', price: { idr: '0' }, quota: QUOTA, per_account_limit: 1,
				sale_starts_at: iso(now + OPEN_IN * 1000), sale_ends_at: iso(now + 71 * 3600e3) }
		}, owner), 'tier').tier;
	ok(events.invoke('golan.event.v1.EventService/PublishEvent', { id: ev.id }, owner), 'publish');
	orgs.close();
	events.close();
	return { eventId: ev.id, tierId: tier.id, opensAt: now + OPEN_IN * 1000 };
}

let queue, orders;

export default function (d) {
	if (!queue) {
		queue = connect(clients.queue, ADDR.queue);
		orders = connect(clients.order, ADDR.order);
	}
	const me = who(`load-${exec.vu.idInTest}`);
	// Arrive spread over the minute before sales open, like a real crowd.
	sleep(Math.max(0, (d.opensAt - Date.now()) / 1000) * Math.random() * 0.9);
	const joined = queue.invoke('golan.queue.v1.QueueService/Join', { event_id: d.eventId, turnstile_token: 'load' }, me);
	if (!check(joined, { joined: (r) => r.status === grpc.StatusOK })) {
		failed.add(1);
		return;
	}
	const start = Date.now();
	let st = joined.message.status;
	while (st.state !== 'QUEUE_STATE_ADMITTED') {
		if (st.state === 'QUEUE_STATE_EXPIRED' || Date.now() - start > 15 * 60e3) {
			failed.add(1);
			return;
		}
		// What the page does: poll about every 15 s, sooner near the front.
		const ahead = Number(st.ahead || 0);
		sleep(st.state === 'QUEUE_STATE_WAITING' && ahead < 500 ? 1 + Math.random() : 10 + Math.random() * 5);
		const r = queue.invoke('golan.queue.v1.QueueService/GetStatus', { event_id: d.eventId }, me);
		if (r.status !== grpc.StatusOK) continue; // a busy moment: try again next poll
		st = r.message.status;
	}
	waited.add(Date.now() - start);
	// A buyer retries a failed tap with the same key, as the page does; the
	// key makes the retry return the first order instead of a second one.
	const req = { tier_id: d.tierId, quantity: 1, idempotency_key: `load-${exec.vu.idInTest}-${d.eventId}`.slice(0, 64), admission_token: st.admissionToken };
	let res;
	for (let i = 0; i < 6; i++) {
		res = orders.invoke('golan.order.v1.OrderService/CreateOrder', req, me);
		if (res.status !== grpc.StatusUnavailable && res.status !== grpc.StatusDeadlineExceeded && res.status !== grpc.StatusInternal) break;
		sleep(2 + Math.random() * 2);
	}
	if (res.status === grpc.StatusOK) sold.add(1);
	else if (res.status === grpc.StatusResourceExhausted) soldOut.add(1);
	else {
		failed.add(1);
		console.warn(`order: ${res.status} ${res.error && res.error.message}`);
	}
}

// k6 only sees what buyers were told; tests/load/referee.sh (run by make
// war-test) checks the databases themselves.
export function teardown(d) {
	console.log(`war: event ${d.eventId} tier ${d.tierId} quota ${QUOTA}`);
}
