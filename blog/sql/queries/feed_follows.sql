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

-- name: GetFeedFollowsByUserId :many
SELECT
  feed_follows.*,
  feeds.name as feed_name,
  feeds.url as feed_url,
  feed_creators.name as creator_name
FROM
  feed_follows
INNER JOIN
  feeds ON feeds.id = feed_follows.feed_id
INNER JOIN
  users AS feed_creators ON feed_creators.id = feeds.user_id
WHERE
  feed_follows.user_id = $1
ORDER BY
  feed_follows.created_at DESC;

-- name: DeleteFeedFollow :exec
DELETE FROM
  feed_follows
WHERE
  user_id = $1
  AND feed_id = $2;