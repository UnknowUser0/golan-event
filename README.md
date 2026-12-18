# Golan Event

Multi-organizer event ticketing built to survive war-ticket spikes with no
downtime, no overselling and no cheating. Organizers sell paid or free
tickets; the platform takes a fee per paid ticket. Payments: Midtrans QRIS.

## Quick start

```bash
cp .env.example .env
docker compose up -d --wait      # COMPOSE_PROFILES=core,dev by default
make tools && make check          # every lint, test and config check, see below
```

`COMPOSE_PROFILES` in `.env` picks containers: `core` (Postgres, Redis, Kafka,
NATS, S3, Logto, Centrifugo, Meilisearch, Qdrant, observability, Envoy) or
`full` (adds imgproxy, ClamAV, Novu). Single profiles are named after
their dependency. To use a managed service instead, drop its profile and point
its URL in `.env` at the provider. There is no "cloud mode" switch: services
only ever see a URL.

Local ports (127.0.0.1 only): Envoy 8080 · Logto 3001 / admin 3002 ·
Grafana 3300 · Centrifugo 8000 · Postgres 5432 · Redis 6379 · Kafka 29092 ·
NATS 4222 · S3 8333 · Meilisearch 7700 · Qdrant 6333 · imgproxy 8088 ·
Novu API 3010 / dashboard 4000.

## Architecture

```
browser / mobile app
   │  HTTPS (Cloudflare in front in production)
   ├── web (SvelteKit SSR + BFF) ──┐
   └── Envoy gateway ◄─────────────┘  gRPC-Web + JSON, Logto JWT check,
         │                             per-user and per-IP rate limits
         ▼  gRPC
   14 Go services, each owning one Postgres schema:
   user · organizer · event · media · inventory · payment · order · ticket
   ledger · queue · checkin · search · notification · payout
         │
         ├── Kafka: domain events through a transactional outbox
         ├── NATS JetStream: jobs (virus scan, payment cancel/refund, sends)
         ├── Redis: seat counters (Lua), waiting room, rate limits
         └── Centrifugo: live queue position and gate attendance
```

War-ticket safety rests on three layers: the waiting room admits buyers at
`QUEUE_ADMIT_PER_SECOND` with signed admission tokens, inventory reserves
seats atomically in Redis and again under a Postgres constraint, and order
holds the saga (reserve, pay by QRIS, issue, or release on timeout) so a
crash at any step never sells a seat twice. The why behind each choice is in
`docs/adr/` (0001 architecture, 0002 Kafka vs NATS, 0008 waiting room).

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

### Design without a backend

```bash
npm run dev:mock -w apps/web     # http://localhost:5173/dev
```

No Envoy, Logto or env file needed: every API call is answered from fixtures
(`apps/web/src/lib/server/mock.ts`) and sign-in is a cookie. `/dev` lists every
page with a sample address and switches between guest, buyer and super admin.
Edit a page or a fixture and the browser updates. Writes (buying, withdrawing…)
succeed without saving anything, except orders and the waiting room, which keep
state in memory so the buy flow can be walked. `DEV_MOCK=1` refuses to start when
`APP_ENV=production`. The home page's fee summary reads `FEE_BPS`, `FEE_FLAT_IDR`,
`PAYOUT_DAY` and `PAYOUT_HOLD_DAYS` (blank hides the numbers; mock mode fills them in).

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

## Environment variables

One file, `.env`, configures the whole stack; Compose passes it to every
container and the k3s manifests read the same names (spec §8). Every variable
below is in `.env.example` with a comment on what it does and how to fill it.
Values marked `dev-only` are placeholders so a fresh clone boots: services
refuse them when `APP_ENV=production`, and no secret has a silent default.
`make env-doc-check` fails if a variable is missing from this table.

| Group | Variables | What for |
|---|---|---|
| App | `APP_ENV`, `WEB_ORIGIN` | `production` turns on the dev-only value check; public web URL for CORS and OAuth redirects. |
| Compose | `COMPOSE_PROJECT_NAME`, `COMPOSE_PROFILES` | Which containers run locally (see Quick start). |
| PostgreSQL | `POSTGRES_USER`, `POSTGRES_PASSWORD`, `POSTGRES_HOST`, `POSTGRES_PORT`, `DATABASE_URL` | One database, one schema per service. |
| Redis | `REDIS_HOST`, `REDIS_PORT`, `REDIS_PASSWORD`, `REDIS_URL` | Seat counters, waiting room, rate limits. |
| Kafka | `KAFKA_BROKERS`, `KAFKA_SASL_USERNAME`, `KAFKA_SASL_PASSWORD` | Domain events. SASL only for a managed cluster. |
| NATS | `NATS_URL`, `NATS_USER`, `NATS_PASSWORD` | Jobs (virus scan, payment cancel and refund, notification sends). |
| Object storage | `S3_ENDPOINT`, `S3_REGION`, `S3_ACCESS_KEY`, `S3_SECRET_KEY`, `S3_FORCE_PATH_STYLE`, `S3_BUCKET_QUARANTINE`, `S3_BUCKET_PUBLIC`, `S3_BUCKET_PRIVATE`, `S3_PUBLIC_ENDPOINT`, `S3_BUCKET_NOVU` | Any S3-compatible store. Uploads land in quarantine until ClamAV clears them; KYC documents stay private. |
| Logto (sign-in) | `LOGTO_ENDPOINT`, `LOGTO_ADMIN_ENDPOINT`, `LOGTO_DB_URL`, `LOGTO_INTERNAL_HOST`, `LOGTO_INTERNAL_PORT`, `LOGTO_API_RESOURCE`, `LOGTO_APP_ID`, `LOGTO_MOBILE_APP_ID`, `LOGTO_APP_SECRET`, `LOGTO_COOKIE_ENCRYPTION_KEY`, `LOGTO_M2M_APP_ID`, `LOGTO_M2M_APP_SECRET`, `GOOGLE_CLIENT_ID`, `GOOGLE_CLIENT_SECRET`, `BOOTSTRAP_SUPERADMIN_EMAIL` | Google-only sign-in. App ids and secrets come from `logto-bootstrap`. |
| Web | `API_URL` | The Envoy gateway as the SvelteKit server sees it. |
| Service addresses | `USER_SVC_ADDR`, `ORGANIZER_SVC_ADDR`, `EVENT_SVC_ADDR`, `MEDIA_SVC_ADDR`, `INVENTORY_SVC_ADDR`, `PAYMENT_SVC_ADDR`, `ORDER_SVC_ADDR`, `TICKET_SVC_ADDR`, `LEDGER_SVC_ADDR`, `QUEUE_SVC_ADDR`, `CHECKIN_SVC_ADDR`, `SEARCH_SVC_ADDR`, `PAYOUT_SVC_ADDR` | gRPC `host:port` for calls between services. |
| Payout keys | `PAYOUT_ENCRYPTION_KEY` | Seals organizer bank account numbers. Losing it makes them unreadable: back it up. |
| Centrifugo | `CENTRIFUGO_URL`, `CENTRIFUGO_API_KEY`, `CENTRIFUGO_TOKEN_HMAC_SECRET`, `CENTRIFUGO_PUBLIC_URL` | Live updates; the public URL is what browsers connect to. |
| Search | `MEILI_URL`, `MEILI_API_KEY`, `QDRANT_URL`, `QDRANT_API_KEY` | Keyword search and similar-event vectors. |
| Embeddings | `EMBEDDING_URL`, `EMBEDDING_API_KEY`, `EMBEDDING_MODEL`, `EMBEDDING_DIMENSIONS` | Any OpenAI-compatible embeddings API (ADR 0006). |
| Images and uploads | `IMGPROXY_URL`, `IMGPROXY_KEY`, `IMGPROXY_SALT`, `CLAMAV_ADDR` | Signed resized images; virus scan of uploads. |
| Novu | `NOVU_API_URL`, `NOVU_API_KEY`, `NOVU_JWT_SECRET`, `NOVU_STORE_ENCRYPTION_KEY`, `NOVU_MONGO_USER`, `NOVU_MONGO_PASSWORD`, `NOVU_SYNC_TARGET_ENVIRONMENT_ID` | Notification workflows (ADR 0010). |
| Email | `SMTP_HOST`, `SMTP_PORT`, `SMTP_SECURE`, `SMTP_USER`, `SMTP_PASSWORD`, `SMTP_FROM`, `SMTP_SENDER_NAME` | The email provider notification-svc sets up in Novu. |
| Push | `FCM_SERVICE_ACCOUNT`, `APNS_KEY_ID`, `APNS_TEAM_ID`, `APNS_BUNDLE_ID`, `APNS_PRIVATE_KEY`, `APNS_PRODUCTION` | Android and iOS push. Empty means off. APNs field names are TODO verifikasi. |
| Observability | `OTEL_EXPORTER_OTLP_ENDPOINT`, `SENTRY_DSN` | Traces, metrics and logs; Sentry is optional. |
| Backup | `BACKUP_KEEP`, `RESTORE_TEST_URL` | Dumps kept, and where the restore test may create a scratch database. |
| Midtrans QRIS | `MIDTRANS_BASE_URL`, `MIDTRANS_SERVER_KEY`, `MIDTRANS_QRIS_ACQUIRER`, `MIDTRANS_WEBHOOK_URL` | Ticket payments. Fees are TODO verifikasi with Midtrans, never hardcoded. |
| Midtrans Iris | `MIDTRANS_PAYOUT_BASE_URL`, `MIDTRANS_PAYOUT_CREATOR_KEY`, `MIDTRANS_PAYOUT_APPROVER_KEY`, `MIDTRANS_PAYOUT_NOTIFICATION_KEY`, `MIDTRANS_PAYOUT_NOTIFICATION_URL` | Organizer payouts, with separate create and approve keys. |
| Orders | `ORDER_PAYMENT_TTL`, `ADMISSION_TOKEN_KEY`, `TICKET_QR_KEY` | How long a QRIS stays payable; waiting-room token key; rotating QR key. The platform fee is set on `/admin/biaya-platform`, not here. |
| Waiting room | `QUEUE_ADMIT_PER_SECOND`, `QUEUE_ADMISSION_TTL`, `QUEUE_OPENS_BEFORE` | Admission rate (set from the war test), time to order, when the room opens. |
| Cloudflare | `TURNSTILE_SITE_KEY`, `TURNSTILE_SECRET_KEY` | Bot check on joining the waiting room. |

The mobile app has its own `apps/mobile/.env.example` (`VITE_*`, build time).

## Tests

| Command | What it runs |
|---|---|
| `make check` | buf lint, Go tests with `-race`, UI, web and mobile checks and unit tests, Compose, Envoy, alert rules, k8s manifests, env docs |
| `make breaking` | `buf breaking` against `main` (skipped while `main` has no protos) |
| `make e2e` | Go end-to-end suite on the running stack: sign-in, organizer KYC, event, payment, ticket, check-in, waiting room, admin |
| `make web-e2e` | Playwright in the browser, desktop and phone: search, event page, sign-in gates. Needs the web app on `E2E_WEB_URL` (default `http://localhost:3000`) and the data `make e2e` leaves |
| `make e2e-fresh` | `e2e` twice from empty volumes. Destroys local data |
| `make war-test`, `make war-chaos` | k6 war tests, see below |

Google sign-in can't be scripted, so the browser tests stop at the Google
button; paying, the ticket QR and gate check-in are covered by the Go suite
against the same services.

GitHub Actions (`.github/workflows/ci.yml`) runs the same checks on manual
dispatch only, so nothing spends Actions minutes on its own.

## Errors, alerts and backups

Sentry is optional: set `SENTRY_DSN` (and `VITE_SENTRY_DSN` for the mobile
app). Go services report Error-level logs and Internal or Unknown RPC
failures; the web app reports server and browser errors. Personal data is
not sent (no user info, cookies, headers, bodies or query strings).

Alert rules for Prometheus are in `config/observability/alerts.yaml`: RPC
error rate above 2%, checkout p99 above 2 s, and any payment reconciliation
mismatch. `make alerts-check` validates them. Details:
`config/observability/README.md`.

`make backup` dumps the golan and logto databases with per-table row counts;
`make backup-test` restores the latest dump into a scratch database and
fails if any count differs. On k3s the same scripts run as CronJobs.

## Deploy (k3s)

Production runs on k3s from `deploy/k8s`: the Go services, web, Envoy,
Logto, Centrifugo, imgproxy and ClamAV, with autoscaling on the war path and
backup CronJobs. Stateful dependencies (Postgres, Redis, Kafka, NATS,
Meilisearch, Qdrant, S3, Novu) come from managed services or operators.

```sh
deploy/k8s/split-env.sh .env.production
kustomize build --load-restrictor LoadRestrictionsNone deploy/k8s | kubectl apply --server-side -f -
```

Image tags, hosts, TLS and the first-run steps are in `deploy/k8s/README.md`.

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
- Run `make check` before pushing; CI runs the same targets when started by hand.

See `docs/adr/` for why things are the way they are.
