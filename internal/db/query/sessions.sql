-- name: CreateSession :one
INSERT INTO sessions DEFAULT VALUES
RETURNING id, coupon_code, coupon_percent, created_at;

-- name: GetSession :one
SELECT id, coupon_code, coupon_percent, created_at
FROM sessions
WHERE id = $1;

-- name: UpdateSessionCoupon :exec
UPDATE sessions
SET coupon_code = $2, coupon_percent = $3
WHERE id = $1;

-- name: ClearSessionCoupon :exec
UPDATE sessions
SET coupon_code = '', coupon_percent = 0
WHERE id = $1;
