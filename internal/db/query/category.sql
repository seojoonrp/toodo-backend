-- name: CreateCategory :one
INSERT INTO categories (
  user_id, name, color_code
) VALUES (
  $1, $2, $3
)
RETURNING id, user_id, name, color_code;

-- name: GetCategory :one
SELECT id, user_id, name, color_code
FROM categories
WHERE id = $1 AND user_id = $2;

-- name: ListCategoriesByUser :many
SELECT id, user_id, name, color_code
FROM categories
WHERE user_id = $1
ORDER BY name ASC;

-- name: UpdateCategory :one
UPDATE categories
SET
  name = $3,
  color_code = $4
WHERE id = $1 AND user_id = $2
RETURNING id, user_id, name, color_code;

-- name: DeleteCategory :exec
DELETE FROM categories
WHERE id = $1 AND user_id = $2;
