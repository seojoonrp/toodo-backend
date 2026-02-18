-- name: CreateRoutine :one
INSERT INTO routines (
  user_id, category_id, type, title, time, start_time, end_time,
  repeat_start, repeat_end, repeat_freq, repeat_days,
  is_on_calendar, is_secret
) VALUES (
  $1, $2, $3, $4, $5, $6, $7,
  $8, $9, $10, $11,
  $12, $13
)
RETURNING id, user_id, category_id, type, title, time, start_time, end_time,
  repeat_start, repeat_end, repeat_freq, repeat_days,
  is_on_calendar, is_secret;

-- name: GetRoutine :one
SELECT id, user_id, category_id, type, title, time, start_time, end_time,
  repeat_start, repeat_end, repeat_freq, repeat_days,
  is_on_calendar, is_secret
FROM routines
WHERE id = $1 AND user_id = $2;

-- name: ListRoutinesByUser :many
SELECT id, user_id, category_id, type, title, time, start_time, end_time,
  repeat_start, repeat_end, repeat_freq, repeat_days,
  is_on_calendar, is_secret
FROM routines
WHERE user_id = $1
ORDER BY repeat_start ASC, id ASC;

-- name: ListRoutinesByDateRange :many
SELECT id, user_id, category_id, type, title, time, start_time, end_time,
  repeat_start, repeat_end, repeat_freq, repeat_days,
  is_on_calendar, is_secret
FROM routines
WHERE user_id = $1
  AND repeat_start <= $3
  AND (repeat_end IS NULL OR repeat_end >= $2)
ORDER BY repeat_start ASC, id ASC;

-- name: ListRoutinesByType :many
SELECT id, user_id, category_id, type, title, time, start_time, end_time,
  repeat_start, repeat_end, repeat_freq, repeat_days,
  is_on_calendar, is_secret
FROM routines
WHERE user_id = $1
  AND type = $2
  AND repeat_start <= $4
  AND (repeat_end IS NULL OR repeat_end >= $3)
ORDER BY repeat_start ASC, id ASC;

-- name: UpdateRoutine :one
UPDATE routines
SET
  category_id = $3,
  title = $4,
  time = $5,
  start_time = $6,
  end_time = $7,
  repeat_start = $8,
  repeat_end = $9,
  repeat_freq = $10,
  repeat_days = $11,
  is_on_calendar = $12,
  is_secret = $13
WHERE id = $1 AND user_id = $2
RETURNING id, user_id, category_id, type, title, time, start_time, end_time,
  repeat_start, repeat_end, repeat_freq, repeat_days,
  is_on_calendar, is_secret;

-- name: DeleteRoutine :exec
DELETE FROM routines
WHERE id = $1 AND user_id = $2;
