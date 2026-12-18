// Is realtime alive? Connects like a browser, subscribes, publishes through the server API and waits for the echo.
//   CENTRIFUGO_URL=https://gevent-rt.example.com CENTRIFUGO_TOKEN_HMAC_SECRET=... CENTRIFUGO_API_KEY=... node scripts/ws-check.mjs
// Secrets come from the environment only. Checks the `event` (public) and `order` (private, signed) namespaces.
import { createRequire } from 'node:module';
import crypto from 'node:crypto';

const { CENTRIFUGO_URL: base, CENTRIFUGO_TOKEN_HMAC_SECRET: secret, CENTRIFUGO_API_KEY: apiKey } = process.env;
if (!base || !secret || !apiKey) {
	console.error('Set CENTRIFUGO_URL, CENTRIFUGO_TOKEN_HMAC_SECRET and CENTRIFUGO_API_KEY.');
	process.exit(2);
}
const { Centrifuge } = createRequire(new URL('../apps/web/package.json', import.meta.url))('centrifuge');
const b64 = (o) => Buffer.from(JSON.stringify(o)).toString('base64url');
const sign = (claims) => {
	const h = `${b64({ alg: 'HS256', typ: 'JWT' })}.${b64({ ...claims, exp: Math.floor(Date.now() / 1000) + 300 })}`;
	return `${h}.${crypto.createHmac('sha256', secret).update(h).digest('base64url')}`;
};
const root = base.replace(/\/$/, '');
const publish = (channel, data) =>
	fetch(`${root}/api/publish`, { method: 'POST', headers: { 'X-API-Key': apiKey, 'Content-Type': 'application/json' }, body: JSON.stringify({ channel, data }) });

const c = new Centrifuge(root.replace(/^http/, 'ws') + '/connection/websocket', { token: sign({ sub: 'ws-check' }), websocket: WebSocket });
const results = [];
const t0 = Date.now();
const done = new Promise((resolve) => setTimeout(resolve, 10_000));
c.on('connected', (x) => console.log(`ok   connected via ${x.transport} in ${Date.now() - t0} ms`));
c.on('error', (e) => console.log('FAIL connect:', JSON.stringify(e.error ?? e)));

const channels = [
	['event:ws-check', {}],
	['order:ws-check', { token: sign({ sub: 'ws-check', channel: 'order:ws-check' }) }]
];
for (const [name, opts] of channels) {
	const sub = c.newSubscription(name, opts);
	sub.on('subscribed', async () => {
		console.log(`ok   subscribed ${name}`);
		const r = await publish(name, { type: 'check' }).catch((e) => ({ ok: false, status: String(e) }));
		if (!r.ok) console.log(`FAIL publish ${name}: HTTP ${r.status}`);
	});
	sub.on('publication', () => {
		console.log(`ok   received  ${name}`);
		results.push(name);
	});
	sub.on('error', (e) => console.log(`FAIL subscribe ${name}:`, JSON.stringify(e.error ?? e)));
	sub.on('unsubscribed', (x) => console.log(`FAIL ${name} refused: code ${x.code} ${x.reason ?? ''}`));
	sub.subscribe();
}
c.connect();
await done;
c.disconnect();
const bad = channels.map(([n]) => n).filter((n) => !results.includes(n));
console.log(bad.length ? `NOT OK: no message on ${bad.join(', ')}` : 'ALL OK: realtime works end to end');
process.exit(bad.length ? 1 : 0);
