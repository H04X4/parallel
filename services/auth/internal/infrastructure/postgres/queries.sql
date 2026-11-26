-- Auth Service: запросы к базе (sqlc).
-- name: CreateUser :one
INSERT INTO users (email, phone, password_hash, display_name, is_guest)
VALUES ($1, $2, $3, $4, $5)
RETURNING id, email, phone, display_name, is_guest, status, created_at, updated_at;

-- name: FindUserByEmail :one
SELECT id, email, phone, password_hash, display_name, is_guest, status, created_at, updated_at
FROM users
WHERE lower(email) = lower($1) AND status = 'active';

-- name: FindUserByID :one
SELECT id, email, phone, password_hash, display_name, is_guest, status, created_at, updated_at
FROM users
WHERE id = $1 AND status <> 'deleted';

-- name: SoftDeleteUser :exec
UPDATE users
SET status = 'deleted',
    email = NULL,
    phone = NULL,
    password_hash = NULL,
    display_name = ''
WHERE id = $1;

-- name: CreateRefreshSession :one
INSERT INTO refresh_sessions (user_id, token_hash, user_agent, ip, expires_at)
VALUES ($1, $2, $3, $4, $5)
RETURNING id;

-- name: FindRefreshSession :one
SELECT id, user_id, token_hash, expires_at, revoked_at
FROM refresh_sessions
WHERE token_hash = $1;

-- name: RevokeRefreshSession :exec
UPDATE refresh_sessions
SET revoked_at = now()
WHERE token_hash = $1 AND revoked_at IS NULL;

-- name: RevokeAllUserSessions :exec
UPDATE refresh_sessions
SET revoked_at = now()
WHERE user_id = $1 AND revoked_at IS NULL;

-- name: DeleteExpiredSessions :exec
DELETE FROM refresh_sessions
WHERE expires_at < now() - interval '7 days';


-- name: RevokeActiveRefreshSession :execrows
UPDATE refresh_sessions
SET revoked_at = now()
WHERE token_hash = $1 AND revoked_at IS NULL AND expires_at > now();
