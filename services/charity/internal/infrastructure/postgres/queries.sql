-- Charity Service: запросы к базе (sqlc).

-- name: ListNeeds :many
SELECT id, title, category, region, organization, recipients,
       min_basket_kopecks, required_categories, priority, source, created_at
FROM charity_needs
WHERE ($1 = '' OR lower(region) = lower($1))
  AND ($2 = '' OR lower(category) = lower($2))
ORDER BY priority DESC, min_basket_kopecks ASC, created_at ASC, id ASC
LIMIT $3;

-- name: GetNeed :one
SELECT id, title, category, region, organization, recipients,
       min_basket_kopecks, required_categories, priority, source, created_at
FROM charity_needs
WHERE id = $1;

-- name: SeedNeed :exec
INSERT INTO charity_needs (id, title, category, region, organization, recipients,
                           min_basket_kopecks, required_categories, priority, source)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
ON CONFLICT (id) DO NOTHING;

-- name: ListAidHistory :many
SELECT id, description, region, amount_kopecks, recipients, confirmed_at, source, report_url
FROM aid_history
WHERE ($1 = '' OR lower(region) = lower($1))
ORDER BY confirmed_at DESC, id ASC
LIMIT $2;

-- name: SeedAidHistory :exec
INSERT INTO aid_history (id, description, region, amount_kopecks, recipients, confirmed_at, source, report_url)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
ON CONFLICT (id) DO NOTHING;

-- name: CreateBudget :one
INSERT INTO charity_budgets (user_id, name, amount_kopecks, recipients,
                             required_categories, restrictions, source)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING id, user_id, name, amount_kopecks, recipients, required_categories,
          restrictions, source, created_at;

-- name: ListBudgets :many
SELECT id, user_id, name, amount_kopecks, recipients, required_categories,
          restrictions, source, created_at
FROM charity_budgets
WHERE user_id = $1
ORDER BY created_at DESC, id ASC;

-- name: GetBudgetForUser :one
SELECT id, user_id, name, amount_kopecks, recipients, required_categories,
          restrictions, source, created_at
FROM charity_budgets
WHERE id = $1 AND user_id = $2;

-- name: CreatePlan :one
INSERT INTO charity_plans (budget_id, plan, covered_needs, remaining_kopecks, efficiency_pct)
VALUES ($1, $2, $3, $4, $5)
RETURNING id, budget_id, plan, covered_needs, remaining_kopecks, efficiency_pct, created_at;

-- name: GetLatestPlan :one
SELECT id, budget_id, plan, covered_needs, remaining_kopecks, efficiency_pct, created_at
FROM charity_plans
WHERE budget_id = $1
ORDER BY created_at DESC, id DESC
LIMIT 1;
