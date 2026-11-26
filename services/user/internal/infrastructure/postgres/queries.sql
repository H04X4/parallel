-- User Service: запросы к профилям (sqlc).

-- name: EnsureProfile :exec
INSERT INTO profiles (user_id)
VALUES ($1)
ON CONFLICT (user_id) DO NOTHING;

-- name: GetProfile :one
SELECT user_id, first_name, last_name, city, avatar_url, favorite_brands,
       restrictions, optimization_settings, onboarding_completed,
       created_at, updated_at
FROM profiles
WHERE user_id = $1;

-- name: UpsertProfile :one
INSERT INTO profiles (user_id, first_name, last_name, city, avatar_url,
                      favorite_brands, restrictions, optimization_settings,
                      onboarding_completed)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
ON CONFLICT (user_id) DO UPDATE SET
    first_name            = EXCLUDED.first_name,
    last_name             = EXCLUDED.last_name,
    city                  = EXCLUDED.city,
    avatar_url            = EXCLUDED.avatar_url,
    favorite_brands       = EXCLUDED.favorite_brands,
    restrictions          = EXCLUDED.restrictions,
    optimization_settings = EXCLUDED.optimization_settings,
    onboarding_completed  = EXCLUDED.onboarding_completed
RETURNING user_id, first_name, last_name, city, avatar_url, favorite_brands,
          restrictions, optimization_settings, onboarding_completed,
          created_at, updated_at;

-- name: DeleteProfile :exec
DELETE FROM profiles
WHERE user_id = $1;
