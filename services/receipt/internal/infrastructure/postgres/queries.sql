-- Receipt Service: запросы к базе чеков (sqlc).
-- Изображения чеков НЕ хранятся: в базе только извлечённые позиции.

-- name: CreateReceipt :one
INSERT INTO receipts (user_id, store_name, purchased_at, total_kopecks, status, method, error_message)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING id, user_id, store_name, purchased_at, total_kopecks, status, method, error_message, created_at, updated_at;

-- name: FindReceipt :one
SELECT id, user_id, store_name, purchased_at, total_kopecks, status, method, error_message, created_at, updated_at
FROM receipts
WHERE id = $1 AND user_id = $2;

-- name: ListReceipts :many
SELECT id, user_id, store_name, purchased_at, total_kopecks, status, method, error_message, created_at, updated_at
FROM receipts
WHERE user_id = $1
ORDER BY created_at DESC;

-- name: DeleteReceipt :exec
DELETE FROM receipts
WHERE id = $1 AND user_id = $2;

-- name: SetReceiptStatus :exec
UPDATE receipts
SET status = $3,
    error_message = $4
WHERE id = $1 AND user_id = $2;

-- name: CreateItem :one
INSERT INTO receipt_items (receipt_id, position, raw_name, qty, price_kopecks, matched_product_id, match_confidence, corrected)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
RETURNING id, receipt_id, position, raw_name, qty, price_kopecks, matched_product_id, match_confidence, corrected;

-- name: ListItems :many
SELECT id, receipt_id, position, raw_name, qty, price_kopecks, matched_product_id, match_confidence, corrected
FROM receipt_items
WHERE receipt_id = $1
ORDER BY position;

-- name: FindItem :one
SELECT id, receipt_id, position, raw_name, qty, price_kopecks, matched_product_id, match_confidence, corrected
FROM receipt_items
WHERE id = $1 AND receipt_id = $2;

-- name: UpdateItem :one
UPDATE receipt_items
SET qty = CASE WHEN $3::boolean THEN $4::numeric ELSE qty END,
    price_kopecks = CASE WHEN $5::boolean THEN $6 ELSE price_kopecks END,
    matched_product_id = CASE WHEN $7::boolean THEN $8::uuid ELSE matched_product_id END,
    corrected = $9
WHERE id = $1 AND receipt_id = $2
RETURNING id, receipt_id, position, raw_name, qty, price_kopecks, matched_product_id, match_confidence, corrected;
