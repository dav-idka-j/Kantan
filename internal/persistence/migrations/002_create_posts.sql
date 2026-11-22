-- migrations/00_create_posts.sql
-- +goose Up
CREATE TABLE posts (
    id INTEGER PRIMARY KEY,
    post_id STRING NOT NULL,
    feed_id STRING NOT NULL,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    data TEXT NOT NULL,
    FOREIGN KEY (feed_id) REFERENCES feeds(feed_id) ON DELETE CASCADE
);

CREATE UNIQUE INDEX posts_post_id_feed_id_idx ON posts(post_id, feed_id);
-- +goose Down
