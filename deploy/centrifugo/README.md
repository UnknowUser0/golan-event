# Centrifugo

Config here is structure only; every secret and URL comes from `.env` via
`CENTRIFUGO_*` variables mapped in `deploy/compose/compose.yaml`.

Namespaces:

- `event:<event_id>` — public stock/status updates for an event page. Anonymous
  read is allowed because the same data is on the public page; only the
  backend publishes (server API).
- `queue:<queue_id>#<user_id>` — a user's own war-queue position. The `#` makes
  it user-limited: only the connection whose token `sub` equals `<user_id>` can
  subscribe.

History of 1 + forced recovery means a reconnecting client gets the latest
position/stock immediately instead of waiting for the next publish.

Connection tokens are HMAC-signed by queue-svc (Phase 2), not Logto tokens,
so Centrifugo never needs to reach Logto. Redis engine lets replicas share
channels.
