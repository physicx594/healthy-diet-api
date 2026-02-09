-- name: ListCoupons :many
SELECT id, title, code, percent, is_enabled, due_date, created_at
FROM coupons
ORDER BY created_at DESC
LIMIT $1 OFFSET $2;

-- name: CountCoupons :one
SELECT count(*) FROM coupons;

-- name: GetCoupon :one
SELECT id, title, code, percent, is_enabled, due_date, created_at
FROM coupons
WHERE id = $1;

-- name: GetCouponByCode :one
SELECT id, title, code, percent, is_enabled, due_date, created_at
FROM coupons
WHERE code = $1;

-- name: CreateCoupon :one
INSERT INTO coupons (title, code, percent, is_enabled, due_date)
VALUES ($1, $2, $3, $4, $5)
RETURNING id, title, code, percent, is_enabled, due_date, created_at;

-- name: UpdateCoupon :one
UPDATE coupons
SET title = $2, code = $3, percent = $4, is_enabled = $5, due_date = $6
WHERE id = $1
RETURNING id, title, code, percent, is_enabled, due_date, created_at;

-- name: DeleteCoupon :exec
DELETE FROM coupons WHERE id = $1;
