-- name: CreateTodo :one
INSERT INTO todos (
  user_id, category_id, routine_id, title, date, time,
  is_on_calendar, is_secret, is_completed, is_deleted
) VALUES (
  $1, $2, $3, $4, $5, $6,
  $7, $8, $9, $10
)
RETURNING id, user_id, category_id, routine_id, title, date, time,
  is_on_calendar, is_secret, is_completed, is_deleted;

-- name: GetTodo :one
SELECT id, user_id, category_id, routine_id, title, date, time,
  is_on_calendar, is_secret, is_completed, is_deleted
FROM todos
WHERE id = $1 AND user_id = $2;

-- name: ListTodosByDateRange :many
SELECT 
  t.id, t.user_id, t.title, t.date, t.time,
  t.is_on_calendar, t.is_secret, t.is_completed,
  c.name AS category_name,
  c.color_code AS category_color
FROM todos t
LEFT JOIN categories c ON t.category_id = c.id
WHERE t.user_id = $1
  AND t.date >= $2
  AND t.date <= $3
ORDER BY t.date ASC, t.time ASC NULLS LAST;

-- name: UpdateTodo :one
UPDATE todos
SET
  category_id = $3,
  title = $4,
  date = $5,
  time = $6,
  is_on_calendar = $7,
  is_secret = $8,
  is_completed = $9
WHERE id = $1 AND user_id = $2
RETURNING id, user_id, category_id, routine_id, title, date, time,
  is_on_calendar, is_secret, is_completed, is_deleted;

-- name: SoftDeleteTodo :one
UPDATE todos
SET is_deleted = TRUE
WHERE id = $1 AND user_id = $2
RETURNING id, user_id, category_id, routine_id, title, date, time,
  is_on_calendar, is_secret, is_completed, is_deleted;

-- name: DeleteTodo :exec
DELETE FROM todos
WHERE id = $1 AND user_id = $2;

-- name: DeleteTodosByRoutineID :exec
DELETE FROM todos
WHERE routine_id = $1 AND user_id = $2;
