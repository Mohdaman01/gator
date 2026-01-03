-- name: CreateFeed :one
INSERT INTO feeds (id,created_at,updated_at,name,url,user_id)
VALUES (
    $1,
    $2,
    $3,
    $4,
    $5,
    $6
)
RETURNING *;

-- name: GetFeeds :many
SELECT * FROM feeds;

-- name: GetFeedByUrl :one
SELECT * FROM feeds WHERE url=$1 LIMIT 1;

-- name: GetFeedById :one
SELECT * FROM feeds WHERE id=$1 LIMIT 1;

-- name: RemoveAllFeeds :exec
DELETE FROM feeds;

-- name: GetNextFeedToFetch :one
SELECT * FROM feeds
WHERE id IN (
    SELECT feed_id FROM feed_follows
    ORDER BY last_fetched_at NULLS FIRST, updated_at ASC
    LIMIT 1
);