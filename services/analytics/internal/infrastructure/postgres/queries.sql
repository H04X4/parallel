-- Analytics Service: запросы к базе событий и агрегатов (sqlc).
-- В events.user_hash попадает только обезличенный хеш идентификатора.

-- name: InsertEvent :one
INSERT INTO events (user_hash, type, payload, created_at)
VALUES ($1, $2, $3::jsonb, $4)
RETURNING id;

-- name: AddDailyMetric :exec
INSERT INTO daily_metrics (day, metric, value, sample_size)
VALUES ($1, $2, $3, $4)
ON CONFLICT (day, metric) DO UPDATE
SET value       = daily_metrics.value + EXCLUDED.value,
    sample_size = daily_metrics.sample_size + EXCLUDED.sample_size;

-- name: ListDailyMetrics :many
SELECT day, metric, value, sample_size
FROM daily_metrics
WHERE metric = $1
ORDER BY day;

-- name: AddReplacementStat :exec
INSERT INTO replacement_stats (day, purpose, replacements, avg_savings_pct)
VALUES ($1, $2, $3, $4)
ON CONFLICT (day, purpose) DO UPDATE
SET replacements = replacement_stats.replacements + EXCLUDED.replacements,
    avg_savings_pct = CASE
        WHEN replacement_stats.replacements + EXCLUDED.replacements = 0 THEN 0
        ELSE round(
            (replacement_stats.avg_savings_pct * replacement_stats.replacements
             + EXCLUDED.avg_savings_pct * EXCLUDED.replacements)
            / (replacement_stats.replacements + EXCLUDED.replacements), 2)
    END;

-- name: ListReplacementStats :many
SELECT day, purpose, replacements, avg_savings_pct
FROM replacement_stats
ORDER BY purpose, day;
