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