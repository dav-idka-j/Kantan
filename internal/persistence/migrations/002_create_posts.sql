-- migrations/00_create_posts.sql
-- +goose Up
CREATE TABLE posts (
    id INTEGER PRIMARY KEY,
    post_id INTEGER NOT NULL,
    feed_id INTEGER NOT NULL,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    data TEXT NOT NULL,
    FOREIGN KEY (feed_id) REFERENCES feed(feed_id) ON DELETE CASCADE
);

CREATE INDEX posts_post_id_idx ON posts(post_id);
-- +goose Down
