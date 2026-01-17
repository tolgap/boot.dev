-- name: CreateUser :one
INSERT INTO
  users (
    id,
    created_at,
    updated_at,
    email,
    hashed_password
  )
VALUES
  (
    gen_random_uuid(),
    NOW(),
    NOW(),
    $1,
    $2
  ) RETURNING *;

-- name: GetUserByEmail :one
SELECT
  *
FROM
  users
WHERE
  email = $1;

-- name: GetUserById :one
SELECT
  *
FROM
  users
WHERE
  id = $1;

-- name: GetUserByRefreshToken :one
SELECT
  users.*
FROM
  users
  INNER JOIN refresh_tokens ON users.id = refresh_tokens.user_id
  AND refresh_tokens.revoked_at IS NULL
WHERE
  refresh_tokens.token = $1
  AND NOW() < refresh_tokens.expires_at;

-- name: UpdateUserPassword :exec
UPDATE
  users
SET
  email = $2,
  hashed_password = $3
WHERE
  id = $1;

-- name: MarkUserChirpyRed :exec
UPDATE
  users
SET
  is_chirpy_red = true
WHERE
  id = $1;

-- name: ResetUsers :exec
DELETE FROM
  users;
