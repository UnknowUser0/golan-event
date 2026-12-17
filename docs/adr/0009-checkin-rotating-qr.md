# ADR 0009 — Check-in with a rotating QR and a gate copy of tickets

Status: accepted · Date: 2026-12-17

## Context

Spec §4 asks for a QR that changes about every 30 seconds, an atomic scan
(one ticket, one entry, even with many gates), official transfer, and
scanners that keep working when the venue's network fails (§11).

## Decision

- **Rotating QR (`pkg/ticketqr`).** Each ticket gets a key
  `HMAC(TICKET_QR_KEY, "ticket-qr:<id>:<code>")`. The holder's page (and the
  mobile app later) draws `GLN1:<ID>:<unix/30>:<8-byte MAC>` every 30 s on
  server time. The gate accepts the current step and one either side, so a
  screenshot dies within about a minute. Transfer changes the code, so the
  old holder's key stops working at once. The browser half is
  `apps/web/src/lib/ticketqr.ts`, pinned to the Go code by one test vector.
- **Gate copy of tickets.** ticket-svc publishes every state change as
  `TicketChanged` (outbox → Kafka `ticket.events`, with a version). checkin-svc
  keeps its own `gate_tickets` table, applying a change only when its version
  is newer, so a late message can't undo a transfer or void. Scans never call
  ticket-svc, so a slow ticket-svc can't stop the doors.
- **Atomic scan.** `INSERT INTO checkins … ON CONFLICT DO NOTHING` on the
  ticket id: the first gate wins and every other gets `ALREADY_USED` with the
  first time. checkin-svc emits `TicketCheckedIn`; ticket-svc marks the ticket
  used, which hides the QR on the holder's page.
- **Offline.** Staff download a manifest (tickets with their QR keys) before
  doors open; the scanner checks QRs locally and uploads later with
  `SyncScans`. The earliest upload wins; later ones come back as duplicates.
- **Live dashboard.** Each scan publishes "something changed" to the private
  Centrifugo channel `gate:<event>`; the page refetches stats at most once a
  second. Only owners and check-in staff get a subscription token.
- Envoy retries a scan only on connection failure, never on a timeout, since
  a retried scan that had landed would read as `ALREADY_USED`.

## Consequences

- The manifest hands QR keys to a staff device. A lost phone can draw valid
  QRs for that event until it ends. Mitigation now: only owner and
  check-in staff can download it, and each download is logged.
  ponytail: no key revocation per device — add a per-event key epoch that
  the owner can bump to kill old manifests.
- Two offline gates can both admit the same ticket; sync flags the second
  as a duplicate for staff to follow up. That is the price of entry
  without a network, and the spec accepts it.
- `TICKET_QR_KEY` is a new secret shared by ticket-svc and checkin-svc.
  Rotating it changes every ticket's QR; do it between events.
