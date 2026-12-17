# 0010 — Notifications through Novu

Status: accepted (Phase 5)

## Context

Buyers need an email when their tickets are issued, when an order is
refunded, and when someone transfers a ticket to them (spec §4, §8a). Push
to the mobile app comes in Phase 7. Novu owns templates, provider
integrations and delivery; we must not hand-click any of that in a
dashboard.

## Decision

1. **Facts in, jobs out.** notification-svc consumes the facts it cares about
   from Kafka (`order.events`: OrderIssued, OrderRefunded; `ticket.events`:
   TicketChanged with state TRANSFER_PENDING) and turns each into a
   `SendJob` on NATS JetStream (`jobs.notify.send`, stream `NOTIFY_JOBS`).
   A separate worker sends each job to Novu. This follows ADR 0002: "sudah
   terjadi" is Kafka, "tolong kerjakan" is NATS.
2. **Idempotent twice.** The NATS message id and the Novu `transactionId`
   are the same key (`order-issued-<order>`, `order-refunded-<order>`,
   `ticket-transfer-<ticket>-<version>`). A replayed fact is dropped by
   JetStream dedupe; a retried job that Novu already accepted gets 409,
   which we count as success. 429, 5xx and network errors retry; other 4xx
   are permanent and land in the logs, not in a retry loop.
3. **Workflows live in the repo (GitOps).** `services/notification-svc/
   internal/notify/workflows/*.json` are embedded in the binary. At start
   the service updates each workflow (`PUT /v2/workflows/{id}`), creates it
   on 404, then syncs it to `NOVU_SYNC_TARGET_ENVIRONMENT_ID` if set
   (spec §8a: update first, create on 404, then sync). Integrations (SMTP,
   FCM) are provisioned the same way from env vars. Provisioning retries
   with backoff for 3 minutes, then the service exits with a clear error.
4. **Escaping.** Payload values reach HTML through Liquid `| escape`, so an
   event title cannot inject markup into an email.
5. **Old facts are skipped.** The consumer group starts at the beginning of
   each topic on first deploy. Records older than 24 hours are skipped so a
   fresh deploy does not email last month's buyers.
6. **Transfer recipients may have no account yet.** Their subscriber id is
   `email:<address>`. When they sign in, their Logto id becomes a separate
   subscriber; we accept that split rather than merging subscribers.

## Push: FCM only (risk)

Superseded by ADR 0012: iOS now uses Novu's APNs integration.


Novu's FCM integration delivers to Android and, through Firebase, to iOS
(APNs key uploaded in the Firebase console). We do not configure Novu's
APNs provider: its credential fields were not verified and one provider is
less to keep in sync. Risk: if Firebase-to-APNs delivery proves unreliable
for iOS, add the APNs integration in `providers()` and a second push step.
Phase 7 registers device tokens (`RegisterPushDevice`) and records the
mobile push-plugin risk in its own ADR.

## Local

`--profile dev` runs `fake-novu` (a dev-only subcommand of the same image,
refuses `APP_ENV=production`) that records triggers at `/fake/triggers`.
`--profile novu` runs self-hosted Novu and Mailpit (`127.0.0.1:8025`) when
the Novu images can be pulled.

## Consequences

- Copy changes are a pull request, reviewed like code.
- Novu is not on the checkout path: if it is down, jobs wait in JetStream
  (3-day retention) and orders still complete.
- Midtrans fees, payout notifications and push devices come in later phases.
