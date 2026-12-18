-- +goose Up
CREATE TABLE partners (
    id            uuid PRIMARY KEY,
    name          text NOT NULL,
    logo_media_id text NOT NULL,
    website_url   text NOT NULL DEFAULT '',
    created_at    timestamptz NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE partners;
