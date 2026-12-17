# Centrifugo

Config here is structure only; every secret and URL comes from `.env` via
`CENTRIFUGO_*` variables mapped in `deploy/compose/compose.yaml`.

Namespaces:

- `event:<event_id>` — public stock/status updates for an event page. Anonymous
  read is allowed because the same data is on the public page; only the
  backend publishes (server API).
- `event:<event_id>` also carries the waiting room's "admitted so far"
  counter (queue-svc), so a buyer sees the line move without polling.
- `gate:<event_id>` — "a scan happened" pings for the organizer's check-in
  dashboard. Private: the namespace allows no client-side subscribe, so only
  a subscription token from checkin-svc (owner/staff of that event) gets in.
  No attendee data goes through it; the page refetches its numbers.

History of 1 + forced recovery means a reconnecting client gets the latest
position/stock immediately instead of waiting for the next publish.

Connection and subscription tokens are HMAC-signed by queue-svc and
checkin-svc, not Logto tokens,
so Centrifugo never needs to reach Logto. Redis engine lets replicas share
channels.
