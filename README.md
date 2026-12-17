# Golan Event

Multi-organizer event ticketing built to survive war-ticket spikes with no
downtime, no overselling and no cheating. Organizers sell paid or free
tickets; the platform takes a fee per paid ticket. Payments: Midtrans QRIS.

## Quick start

```bash
cp .env.example .env
docker compose up -d --wait      # profile "core" by default
make tools && make check          # lint, tests, design tokens, compose, envoy
```

`COMPOSE_PROFILES` in `.env` picks containers: `core` (Postgres, Redis, Kafka,
NATS, S3, Logto, Centrifugo, observability, Envoy) or `full` (adds
Meilisearch, Qdrant, imgproxy, ClamAV, Novu). Single profiles are named after
their dependency. To use a managed service instead, drop its profile and point
its URL in `.env` at the provider.

Local ports (127.0.0.1 only): Envoy 8080 · Logto 3001 / admin 3002 ·
Grafana 3300 · Centrifugo 8000 · Postgres 5432 · Redis 6379 · Kafka 29092 ·
NATS 4222 · S3 8333 · Meilisearch 7700 · Qdrant 6333 · imgproxy 8088 ·
Novu API 3010 / dashboard 4000.

## Layout

```
apps/web          SvelteKit (SSR + BFF)            — Phase 1
apps/mobile       Tauri v2 + Svelte                — later phase
packages/ui       design tokens (Ruang Tamu)
services/<x>-svc  Go gRPC services                 — from Phase 1
proto/            gRPC contracts (buf); gen/go is generated, committed
pkg/              Go code shared by 2+ services
deploy/           compose, envoy, centrifugo, observability, k8s
docs/adr/         architecture decisions
```

## Rules of the road

- Never commit `.env` or any secret. `.env.example` holds `dev-only`
  placeholders only; services refuse them when `APP_ENV=production`.
- Services touch only their own schema; cross-service changes go through the
  transactional outbox (Kafka events) or NATS jobs, never both for one type.
- Run `make check` before pushing; CI runs the same targets.

See `docs/adr/` for why things are the way they are.
