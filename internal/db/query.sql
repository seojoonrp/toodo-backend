-- name: CreateUser :one
INSERT INTO users (email, nickname, provider, social_id)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: GetUserByID :one
SELECT * FROM users
WHERE id = $1 LIMIT 1;