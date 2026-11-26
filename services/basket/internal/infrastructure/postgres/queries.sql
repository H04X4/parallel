-- Basket Service: запросы к базе корзин (sqlc).
-- Все выборки привязаны к user_id: пользователь видит только свои корзины.

-- name: CreateBasket :one
INSERT INTO baskets (user_id, title, store_id, origin, status)
VALUES ($1, $2, $3, $4, 'active')
RETURNING id, user_id, title, store_id, last_mode, status, origin, created_at, updated_at;

-- name: FindBasket :one
SELECT id, user_id, title, store_id, last_mode, status, origin, created_at, updated_at
FROM baskets
WHERE id = $1 AND user_id = $2;

-- name: ListBaskets :many
SELECT id, user_id, title, store_id, last_mode, status, origin, created_at, updated_at
FROM baskets
WHERE user_id = $1
ORDER BY updated_at DESC;

-- name: UpdateBasket :one
UPDATE baskets
SET title     = CASE WHEN $3::boolean THEN $4 ELSE title END,
    store_id  = CASE WHEN $5::boolean THEN $6::uuid ELSE store_id END,
    last_mode = CASE WHEN $7::boolean THEN $8 ELSE last_mode END
WHERE id = $1 AND user_id = $2
RETURNING id, user_id, title, store_id, last_mode, status, origin, created_at, updated_at;

-- name: DeleteBasket :exec
DELETE FROM baskets
WHERE id = $1 AND user_id = $2;

-- name: CreateItem :one
INSERT INTO basket_items (basket_id, product_id, name, brand, qty, unit_price_kopecks, weight_g, locked, sort_order)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
RETURNING id, basket_id, product_id, name, brand, qty, unit_price_kopecks, weight_g, locked, sort_order, created_at;

-- name: ListItems :many
SELECT id, basket_id, product_id, name, brand, qty, unit_price_kopecks, weight_g, locked, sort_order, created_at
FROM basket_items
WHERE basket_id = $1
ORDER BY sort_order, created_at;

-- name: FindItem :one
SELECT id, basket_id, product_id, name, brand, qty, unit_price_kopecks, weight_g, locked, sort_order, created_at
FROM basket_items
WHERE id = $1 AND basket_id = $2;

-- name: FindItemByProduct :one
SELECT id, basket_id, product_id, name, brand, qty, unit_price_kopecks, weight_g, locked, sort_order, created_at
FROM basket_items
WHERE basket_id = $1 AND product_id = $2
ORDER BY sort_order
LIMIT 1;

-- name: AddItemQty :one
UPDATE basket_items
SET qty = qty + $3
WHERE id = $1 AND basket_id = $2
RETURNING id, basket_id, product_id, name, brand, qty, unit_price_kopecks, weight_g, locked, sort_order, created_at;

-- name: UpdateItem :one
UPDATE basket_items
SET qty    = CASE WHEN $3::boolean THEN $4::numeric ELSE qty END,
    locked = CASE WHEN $5::boolean THEN $6 ELSE locked END
WHERE id = $1 AND basket_id = $2
RETURNING id, basket_id, product_id, name, brand, qty, unit_price_kopecks, weight_g, locked, sort_order, created_at;

-- name: DeleteItem :exec
DELETE FROM basket_items
WHERE id = $1 AND basket_id = $2;

-- name: TouchBasket :exec
UPDATE baskets SET updated_at = now() WHERE id = $1;

-- name: LockBasket :one
SELECT id, user_id, title, store_id, last_mode, status, origin, created_at, updated_at
FROM baskets WHERE id = $1 AND user_id = $2 FOR UPDATE;

-- name: CloneItems :exec
INSERT INTO basket_items (basket_id, product_id, name, brand, qty, unit_price_kopecks, weight_g, locked, sort_order)
SELECT sqlc.arg(target_id), product_id, name, brand, qty, unit_price_kopecks, weight_g, locked, sort_order
FROM basket_items AS source WHERE source.basket_id = sqlc.arg(source_id);

-- name: DeleteOwnedBasket :execrows
DELETE FROM baskets WHERE id = $1 AND user_id = $2;

-- name: DeleteExistingItem :execrows
DELETE FROM basket_items WHERE id = $1 AND basket_id = $2;
