-- name: GetAllStats :many
SELECT * FROM data;

-- name: CreateStat :one
INSERT INTO data (id, category, value, created_at)
VALUES (
  $1, $2, $3, NOW()
)
RETURNING *; 

-- name: GetStatsByCategory :many
SELECT * FROM data
WHERE category = $1; 

-- name: DeleteStat :exec
DELETE FROM data
WHERE id = $1;
