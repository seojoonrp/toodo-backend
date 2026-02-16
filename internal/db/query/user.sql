-- name: CreateUser :one
INSERT INTO users (
  email, provider, social_id, apple_refresh_token
) VALUES (
  $1, $2, $3, $4
)
RETURNING *;

-- name: AgreeToTerms :one
UPDATE users
SET is_agreed = TRUE,
  agreed_at = NOW(),
  updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: GetUserByID :one
SELECT * FROM users
WHERE id = $1 LIMIT 1;

-- name: GetUserBySocialID :one
SELECT * FROM users
WHERE provider = $1 AND social_id = $2 LIMIT 1;

-- name: SetUserProfile :one
UPDATE users
SET nickname = $2,
    profile_color = $3,
    updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: UpdateAppleRefreshToken :exec
UPDATE users
SET apple_refresh_token = $2,
  updated_at = NOW()
WHERE id = $1;

-- name: DeleteUser :exec
DELETE FROM users
WHERE id = $1;