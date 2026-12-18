-- +goose Up
-- Multi-day events: a ticket for every day gets in once per day.
ALTER TABLE gate_tickets ADD COLUMN tier_day integer NOT NULL DEFAULT 0;
ALTER TABLE checkins ADD COLUMN day integer NOT NULL DEFAULT 1;
ALTER TABLE checkins DROP CONSTRAINT checkins_pkey;
ALTER TABLE checkins ADD PRIMARY KEY (ticket_id, day);

-- +goose Down
ALTER TABLE checkins DROP CONSTRAINT checkins_pkey;
DELETE FROM checkins a USING checkins b WHERE a.ticket_id = b.ticket_id AND a.day > b.day;
ALTER TABLE checkins ADD PRIMARY KEY (ticket_id);
ALTER TABLE checkins DROP COLUMN day;
ALTER TABLE gate_tickets DROP COLUMN tier_day;
