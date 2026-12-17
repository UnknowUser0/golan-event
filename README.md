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
NATS, S3, Logto, Centrifugo, Meilisearch, Qdrant, observability, Envoy) or
`full` (adds imgproxy, ClamAV, Novu). Single profiles are named after
their dependency. To use a managed service instead, drop its profile and point
its URL in `.env` at the provider.

Local ports (127.0.0.1 only): Envoy 8080 · Logto 3001 / admin 3002 ·
Grafana 3300 · Centrifugo 8000 · Postgres 5432 · Redis 6379 · Kafka 29092 ·
NATS 4222 · S3 8333 · Meilisearch 7700 · Qdrant 6333 · imgproxy 8088 ·
Novu API 3010 / dashboard 4000.

## Signing in locally (Logto + Google)

Logto runs in the `core` profile; its admin console is http://localhost:3002.
Everything that can be automated is done by one idempotent job:

```bash
docker compose run --rm logto-bootstrap
```

On the first run it stops and prints a short checklist (create the
"Golan Bootstrap" machine-to-machine app with Management API access, put its
id/secret in `.env`). Run it again and it creates the API resource, the web
and mobile apps, the access-token claims and the Google-only sign-in, then
prints `LOGTO_APP_ID`, `LOGTO_APP_SECRET` and `LOGTO_MOBILE_APP_ID` for
`.env`. With `GOOGLE_CLIENT_ID/SECRET` empty it prints the Google Cloud steps
and the redirect URI to register. Re-running never duplicates anything.

The first super admin is the Google account whose verified email matches
`BOOTSTRAP_SUPERADMIN_EMAIL` (only while no super admin exists). Later ones:
`docker compose exec user-svc /app grant-superadmin --email <addr>` (audited).

## Web app

```bash
npm ci
npm run dev -w apps/web          # http://localhost:5173, talks to Envoy :8080
```

`apps/web` reads its env at start and refuses to boot with a missing value.
The `web` compose profile builds the production image (`apps/web/Dockerfile`)
for environments where `LOGTO_ENDPOINT` is a real hostname: `localhost` can't
mean the same thing to the browser and to a container.

## War tests (spec §12)

```bash
make war-test  WAR_VUS=50000 WAR_QUOTA=1000 WAR_OPEN_IN_SECONDS=60
make war-chaos WAR_VUS=2000  WAR_QUOTA=300  WAR_OPEN_IN_SECONDS=25
```

k6 runs in the `load` compose profile against the stack you have up. Every
buyer signs in, joins the waiting room, waits for admission and orders one
free ticket. The run fails if more tickets are sold than the quota or if any
buyer hits an unexpected error; `tests/load/referee.sh` then checks seats,
orders and tickets agree in Postgres. `war-chaos` kills inventory, restarts
order and queue and freezes Redis mid-sale, and passes only if nothing is
oversold. 50,000 virtual users need a dedicated load machine; a laptop
manages a few thousand.

## Check-in at the gate

Ticket holders open their ticket page; the QR there changes every 30 s, so
a screenshot is refused (`QR kedaluwarsa`). Owners and check-in staff open
**Kelola acara → Check-in**: it scans with the phone camera where the
browser supports it (Chrome on Android) or takes a USB/Bluetooth scanner as
keyboard input, and shows live attendance. Offline scanning is in the
mobile app's **Mode panitia**. Design and trade-offs: `docs/adr/0009`.

## Search

search-svc keeps Meilisearch (keyword search, filters, facets) and Qdrant
(similar events, recommendations) in step with `event.events`. If either
store is empty when it starts, it replays the topic from the beginning, so
wiping both rebuilds the index. Embeddings come from any OpenAI-compatible
endpoint: locally `--profile dev` runs a fake one, `--profile embeddings`
runs the real model on CPU. Model choice: `docs/adr/0006`.

## Notifications

notification-svc turns order and ticket facts into emails through Novu:
tickets issued, order refunded, ticket transfer offered. Workflows live in
`services/notification-svc/internal/notify/workflows/` and are pushed to
Novu at startup (update, create on 404, then sync to
`NOVU_SYNC_TARGET_ENVIRONMENT_ID`). Email goes out through the SMTP
integration built from `SMTP_*`; push uses `FCM_SERVICE_ACCOUNT` (Android) and `APNS_*` (iOS). Locally
`--profile dev` runs `fake-novu`, which only records what would be sent:
`curl -H "Authorization: ApiKey $NOVU_API_KEY" localhost:3011/fake/triggers`.
Design: `docs/adr/0010`.

## Mobile app

`apps/mobile` is Tauri v2 + Svelte: tickets with the rotating QR (works
offline), war-ticket reminders, push, and **Mode panitia** for scanning at
the gate with or without signal. Buying opens the web checkout. Design and
risks: `docs/adr/0012`.

```sh
cp apps/mobile/.env.example apps/mobile/.env   # your LAN IP, LOGTO_MOBILE_APP_ID
npm test -w @golan/mobile
npm run tauri -w @golan/mobile android init    # once, on a machine with the Android SDK
npm run tauri -w @golan/mobile android dev     # or: ios init / ios dev (macOS + Xcode)
```

Before a store build: put Firebase's `google-services.json` in the
generated Android project, enable Push Notifications and add
`NSCameraUsageDescription` in the iOS project, and set `FCM_SERVICE_ACCOUNT`
and `APNS_*` for notification-svc (APNs field names are still TODO
verifikasi). `cargo check` in `apps/mobile/src-tauri` needs
`libwebkit2gtk-4.1-dev` on Linux.

## Payouts and admin

Ticket money stays pending until the event is over plus the hold days, then
organizers can withdraw it; withdrawals are paid on the payout date (default
the 5th, 10:00 WIB cutoff) through Midtrans Iris, submitted by one super
admin and approved by another. Payout day, cutoff, hold and minimum are
edited on `/admin/payout`, per organization if needed; the platform fee on
`/admin/biaya-platform` (seeded 5% + Rp0, change it there). Every admin and
money action lands in `audit.events` and on `/admin/audit`. Locally
`--profile dev` runs `fake-iris` on `127.0.0.1:8091`. Design:
`docs/adr/0011`.

## Layout

```
apps/web          SvelteKit (SSR + BFF)            — Phase 1
apps/mobile       Tauri v2 + Svelte (adapter-static) — Phase 7
packages/ui       tokens, types, QR, shared Svelte components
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
