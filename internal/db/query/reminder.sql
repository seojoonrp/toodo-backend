-- name: CreateReminder :one
INSERT INTO reminders (
  user_id, title, date
) VALUES (
  $1, $2, $3
)
RETURNING id, user_id, title, date;

-- name: GetReminder :one
SELECT id, user_id, title, date 
FROM reminders
WHERE id = $1 AND user_id = $2;

-- name: ListRemindersByMonth :many
SELECT id, user_id, title, date 
FROM reminders
WHERE user_id = $1 
  AND date >= $2 
  AND date <= $3
ORDER BY date ASC, id DESC;

-- name: UpdateReminder :one
UPDATE reminders
SET 
  title = $3, 
  date = $4
WHERE id = $1 AND user_id = $2
RETURNING id, user_id, title, date;

-- name: DeleteReminder :exec
DELETE FROM reminders
WHERE id = $1 AND user_id = $2;