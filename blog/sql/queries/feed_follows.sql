-- name: CreateFeedFollow :one
WITH created_feed_follow AS (
  INSERT INTO
    feed_follows (user_id, feed_id, created_at, updated_at)
  VALUES ($1, $2, $3, $4) RETURNING *
)
SELECT
  created_feed_follow.*,
  sqlc.embed(users),
  sqlc.embed(feeds)
FROM
  created_feed_follow
INNER JOIN
  users ON users.id = created_feed_follow.user_id
INNER JOIN
  feeds ON feeds.id = created_feed_follow.feed_id;