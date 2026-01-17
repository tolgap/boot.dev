-- name: CreateFeed :one
INSERT INTO
  feeds (user_id, name, url, created_at, updated_at)
VALUES (
  $1,
  $2,
  $3,
  $4,
  $5
) RETURNING *;

-- name: GetFeeds :many
SELECT
  feeds.*, sqlc.embed(users)
FROM
  feeds
INNER JOIN
  users ON users.id = feeds.user_id
ORDER BY
  feeds.created_at DESC;

-- name: GetFeedByUrl :one
SELECT
  *
FROM
  feeds
WHERE
  feeds.url = $1;

-- name: MarkFeedFetched :exec
UPDATE
  feeds
SET
  last_fetched_at = $2,
  updated_at = $3
WHERE
  id = $1;

-- name: GetNextFeedToFetch :one
SELECT
  *
FROM
  feeds
ORDER BY
  last_fetched_at ASC NULLS FIRST
LIMIT
  1;