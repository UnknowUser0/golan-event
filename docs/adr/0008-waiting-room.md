# ADR 0008 — Waiting room on Redis, Turnstile at the door

Status: accepted · Date: 2026-12-17

## Context
A war sale sends tens of thousands of signed-in buyers at one event within
seconds. Checkout must only see a steady flow it can serve, everyone who
arrived before the sale opens must get a fair (random) place, and a script
must not be able to buy faster than a person.

## Decision
- **queue-svc keeps the line in Redis only**: a ZSET per event. Buyers who
  join before the sale opens get a random score (shuffle); later buyers are
  scored by arrival time and go behind them. A cursor advances
  `QUEUE_ADMIT_PER_SECOND` places a second; one replica wins each second's
  lock, so replicas never double the rate.
- **Admission is a short-lived HMAC token** (`ADMISSION_TOKEN_KEY`, TTL
  `QUEUE_ADMISSION_TTL`) bound to the account and event. order-svc refuses an
  order for a waiting-room event without a valid token for that buyer.
- **Turnstile once, at Join**, verified server-side with the caller's IP from
  Envoy. Joining is also limited per account (10/minute).
- **Position is pushed by Centrifugo** (`event:<id>` channel, history 1) and
  the page polls slowly as a fallback; countdowns use server time.

## Consequences
- If Redis is lost the line is lost and buyers rejoin; nobody is oversold,
  because inventory guards stock in its own Lua script and Postgres. Run Redis
  with AOF/replica in production.
  `// ponytail: single Redis — Redis Cluster with the event id as hash tag`
- Cloudflare's test keys are refused when `APP_ENV=production`.
- `make war-test` (k6) and `make war-chaos` check this end to end; the referee
  compares sold seats, orders and tickets in Postgres afterwards.
