# 0011 — Organizer payouts through Midtrans Iris

Status: accepted (Phase 6)

## Context

Organizers are paid what they sold minus the platform fee (spec §6). Money
must never leave twice, never leave before the event has happened, and one
leaked key or one admin must not be able to move it alone. Payout days,
cutoffs and holds are business settings that admins change without a
deploy.

## Decision

1. **Pending until the event is over.** ledger-svc books every paid order
   to the organizer's `org_pending` account, tagged with its event.
   payout-svc tracks each event that holds money (`event_holds`, from
   `OrderIssued`); once `ends_at + hold_days_after_event` passes it emits
   `FundsReleased` and ledger-svc moves that event's pending balance to
   `org_available`. A hidden or cancelled event freezes its hold; a
   rescheduled one moves it. Sales booked after the release go straight to
   available (a marker transaction records the release).
2. **Withdraw any time, paid on the payout date.** An owner or finance
   member requests an amount up to `released − (requested + batched +
   paid)`, checked under a per-organization lock, so ten concurrent taps
   can never over-commit. The daily scheduler (every minute, one replica via
   an advisory lock) builds one batch per organization per period
   (`UNIQUE(org, period)`) on the payout date after the cutoff, FIFO, and
   stops at the first request that no longer fits.
3. **Policies are data.** `payout_policies` holds the default (seeded: day 5,
   10:00 Asia/Jakarta, hold 7 days, minimum Rp50.000, shift to the next
   business day) and per-organization overrides, edited on the admin page
   and audited. Weekends shift; public holidays do not yet
   (`ponytail` in `schedule.go`).
4. **Maker and approver.** A super admin submits a batch to Iris with the
   creator key; a *different* super admin approves it (with the OTP if the
   account requires one) with the approver key. Two Iris users, two keys.
   The bank account number is stored sealed in organizer-svc and is only
   revealed to payout-svc over an internal RPC with no public route.
5. **Status comes from Iris.** The notification on
   `/webhooks/midtrans-payouts` is checked against `Iris-Signature`
   (sha512 of body + key), then payout-svc asks Iris for the payout itself
   and acts only on that answer, so a forged body changes nothing. Open
   batches are also polled. `completed` must match the batch amount;
   `failed`/`rejected` free the withdrawals for the next period. A submit
   whose answer was lost becomes `submit_unknown` and an admin resolves it
   with the Iris reference, never by submitting twice.
6. **Every money and admin action is a Kafka fact.** `audit.events` (kept
   forever) gets a record from organizer, user, event, order and payout
   services through each one's outbox, in the action's own transaction.
   user-svc stores the trail for the admin audit page.

## Consequences

- A refund after a payout leaves the available balance negative; it is
  netted against the organizer's next sales.
- Iris fees are not modelled yet: spec §5 keeps them "TODO verifikasi"
  with Midtrans, and nothing hardcodes them.
- Locally `--profile dev` runs `fake-iris` (same image, refuses
  `APP_ENV=production`); account `0000000000` fails on approval.
