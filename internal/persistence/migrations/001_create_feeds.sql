-- migrations/001_create_feeds.sql
-- +goose Up
CREATE TABLE feeds (
    id INTEGER PRIMARY KEY,
    feed_id STRING NOT NULL,
    title STRING NOT NULL,
    last_update DATETIME DEFAULT CURRENT_TIMESTAMP,
    is_updating BOOLEAN DEFAULT FALSE
);

CREATE UNIQUE INDEX feeds_feed_id_idx ON feeds(feed_id);
-- +goose Down
