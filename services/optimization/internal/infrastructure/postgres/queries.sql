-- Optimization Service: история запусков алгоритма (sqlc).

-- name: SaveRun :one
INSERT INTO optimization_runs (user_id, basket_id, mode, request, result, savings_kopecks, savings_pct, status)
VALUES ($1, $2, $3, $4, $5, $6, $7::float8, $8)
RETURNING id, user_id, basket_id, mode, savings_kopecks, savings_pct::float8 AS savings_pct, status, created_at;

-- name: ListRuns :many
SELECT id, user_id, basket_id, mode, savings_kopecks, savings_pct::float8 AS savings_pct, status, created_at
FROM optimization_runs
WHERE user_id = $1
  AND ($2::uuid IS NULL OR basket_id = $2)
ORDER BY created_at DESC
LIMIT $3;

-- name: FindRun :one
SELECT id, user_id, basket_id, mode, request, result, savings_kopecks, savings_pct::float8 AS savings_pct, status, created_at
FROM optimization_runs
WHERE id = $1 AND user_id = $2;

-- name: SaveVariant :one
INSERT INTO saved_alternatives (run_id, user_id, basket_id, label, variant)
VALUES ($1, $2, $3, $4, $5)
RETURNING id, label, created_at;

-- name: ListSavedVariants :many
SELECT id, run_id, label, variant, created_at
FROM saved_alternatives
WHERE run_id = $1 AND user_id = $2
ORDER BY created_at DESC;

-- name: CountUserRuns :one
SELECT count(*) FROM optimization_runs WHERE user_id = $1;
