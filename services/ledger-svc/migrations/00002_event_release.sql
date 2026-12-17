-- +goose Up
-- Phase 6: an organizer's money for an event moves from org_pending to
-- org_available once payout-svc releases that event (hold period over).
-- Transactions remember their event so the release knows what to move.
-- Rows booked before this migration have no event and are never released
-- automatically: book a correcting transaction for them by hand.
ALTER TABLE transactions ADD COLUMN event_id uuid;
CREATE INDEX transactions_event_idx ON transactions (event_id) WHERE event_id IS NOT NULL;

-- +goose Down
DROP INDEX transactions_event_idx;
ALTER TABLE transactions DROP COLUMN event_id;
