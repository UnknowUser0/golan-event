-- +goose Up
-- Double-entry ledger (spec §4): every transaction's entries sum to zero.
-- amount > 0 is a debit, < 0 a credit. Accounts:
--   midtrans_clearing      money Midtrans holds for us (asset)
--   suspense               paid, not yet attributed to an issued order
--   platform_fee_revenue   our fee
--   org_pending            owed to an organizer, not yet withdrawable
--   org_available          owed to an organizer, withdrawable (phase 6)
CREATE TABLE transactions (
  id              uuid PRIMARY KEY,
  kind            text NOT NULL,
  reference       text NOT NULL,           -- order id, payout id, ...
  organization_id uuid,
  -- One booking per source fact: a redelivered event books nothing.
  source          text NOT NULL UNIQUE,
  created_at      timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX transactions_reference_idx ON transactions (reference);

CREATE TABLE entries (
  id              bigserial PRIMARY KEY,
  transaction_id  uuid NOT NULL REFERENCES transactions (id),
  account         text NOT NULL CHECK (account IN ('midtrans_clearing', 'suspense', 'platform_fee_revenue', 'org_pending', 'org_available')),
  organization_id uuid,
  amount          bigint NOT NULL CHECK (amount <> 0),
  created_at      timestamptz NOT NULL DEFAULT now(),
  CHECK ((account LIKE 'org_%') = (organization_id IS NOT NULL))
);
CREATE INDEX entries_org_idx ON entries (organization_id, id DESC) WHERE organization_id IS NOT NULL;
CREATE INDEX entries_txn_idx ON entries (transaction_id);

-- +goose StatementBegin
CREATE FUNCTION entries_balanced() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
  IF (SELECT sum(amount) FROM entries WHERE transaction_id = NEW.transaction_id) <> 0 THEN
    RAISE EXCEPTION 'ledger transaction % does not balance', NEW.transaction_id;
  END IF;
  RETURN NULL;
END $$;
-- +goose StatementEnd
-- Checked at COMMIT, after all legs of the transaction are in.
CREATE CONSTRAINT TRIGGER entries_balanced AFTER INSERT ON entries
  DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION entries_balanced();

-- +goose StatementBegin
CREATE FUNCTION ledger_append_only() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
  RAISE EXCEPTION 'the ledger is append-only: book a correcting transaction instead';
END $$;
-- +goose StatementEnd
CREATE TRIGGER entries_append_only BEFORE UPDATE OR DELETE ON entries FOR EACH ROW EXECUTE FUNCTION ledger_append_only();
CREATE TRIGGER transactions_append_only BEFORE UPDATE OR DELETE ON transactions FOR EACH ROW EXECUTE FUNCTION ledger_append_only();

-- +goose Down
DROP TABLE entries;
DROP TABLE transactions;
DROP FUNCTION ledger_append_only;
DROP FUNCTION entries_balanced;
