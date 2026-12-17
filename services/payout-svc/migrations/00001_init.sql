-- +goose Up
-- Payout rules (spec §6). The row with organization_id NULL is the platform
-- default; any other row is a full override for one organizer.
CREATE TABLE payout_policies (
  organization_id            uuid UNIQUE NULLS NOT DISTINCT,
  payout_day_of_month        int NOT NULL CHECK (payout_day_of_month BETWEEN 1 AND 28),
  cutoff_time                time NOT NULL,
  timezone                   text NOT NULL,
  hold_days_after_event      int NOT NULL CHECK (hold_days_after_event BETWEEN 0 AND 365),
  min_withdrawal_amount      bigint NOT NULL CHECK (min_withdrawal_amount >= 0),
  shift_to_next_business_day boolean NOT NULL,
  updated_by                 text NOT NULL,
  updated_at                 timestamptz NOT NULL DEFAULT now()
);
-- Seed (idempotent, spec §8a): the 5th of each month, requests in by 10:00
-- WIB, money held 7 days after an event ends, Rp50.000 minimum. All of it is
-- editable from the admin dashboard.
INSERT INTO payout_policies (organization_id, payout_day_of_month, cutoff_time, timezone, hold_days_after_event,
  min_withdrawal_amount, shift_to_next_business_day, updated_by)
VALUES (NULL, 5, '10:00', 'Asia/Jakarta', 7, 50000, true, 'migration')
ON CONFLICT (organization_id) DO NOTHING;

-- One row per event that sold paid tickets: when its money may be released.
CREATE TABLE event_holds (
  event_id        uuid PRIMARY KEY,
  organization_id uuid NOT NULL,
  ends_at         timestamptz NOT NULL,
  -- Hidden by moderation: nothing is released until an admin restores it.
  frozen          boolean NOT NULL DEFAULT false,
  released_at     timestamptz
);
CREATE INDEX event_holds_due_idx ON event_holds (ends_at) WHERE released_at IS NULL;

CREATE TABLE batches (
  id              uuid PRIMARY KEY,
  organization_id uuid NOT NULL,
  period          text NOT NULL CHECK (period ~ '^[0-9]{4}-[0-9]{2}$'),
  amount          bigint NOT NULL CHECK (amount > 0),
  status          text NOT NULL CHECK (status IN ('pending_submit', 'submitting', 'submit_unknown',
                    'awaiting_approval', 'approved', 'processing', 'completed', 'failed', 'rejected')),
  reference_no    text UNIQUE,
  maker_id        text NOT NULL DEFAULT '',
  approver_id     text NOT NULL DEFAULT '',
  bank_code       text NOT NULL DEFAULT '',
  account_last4   text NOT NULL DEFAULT '',
  error           text NOT NULL DEFAULT '',
  created_at      timestamptz NOT NULL DEFAULT now(),
  updated_at      timestamptz NOT NULL DEFAULT now(),
  -- Spec §6: a batch per organizer per period, so a re-run builds nothing twice.
  UNIQUE (organization_id, period)
);
CREATE INDEX batches_status_idx ON batches (status, created_at DESC);

CREATE TABLE withdrawals (
  id              uuid PRIMARY KEY,
  organization_id uuid NOT NULL,
  amount          bigint NOT NULL CHECK (amount > 0),
  status          text NOT NULL CHECK (status IN ('requested', 'batched', 'paid', 'failed', 'cancelled')),
  batch_id        uuid REFERENCES batches (id),
  requested_by    text NOT NULL,
  failure_reason  text NOT NULL DEFAULT '',
  created_at      timestamptz NOT NULL DEFAULT now(),
  updated_at      timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX withdrawals_org_idx ON withdrawals (organization_id, created_at DESC);
CREATE INDEX withdrawals_requested_idx ON withdrawals (organization_id, created_at) WHERE status = 'requested';

CREATE TABLE outbox (
  id         bigserial PRIMARY KEY,
  topic      text NOT NULL,
  key        text NOT NULL,
  type       text NOT NULL,
  payload    bytea NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE outbox;
DROP TABLE withdrawals;
DROP TABLE batches;
DROP TABLE event_holds;
DROP TABLE payout_policies;
