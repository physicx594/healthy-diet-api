-- name: CreateOrder :one
INSERT INTO orders (name, email, tel, address, message, products, total, final_total, is_paid, create_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
RETURNING id, name, email, tel, address, message, products, total, final_total, is_paid, create_at;

-- name: GetOrder :one
SELECT id, name, email, tel, address, message, products, total, final_total, is_paid, create_at
FROM orders
WHERE id = $1;

-- name: ListOrders :many
SELECT id, name, email, tel, address, message, products, total, final_total, is_paid, create_at
FROM orders
ORDER BY create_at DESC
LIMIT $1 OFFSET $2;

-- name: CountOrders :one
SELECT count(*) FROM orders;

-- name: UpdateOrderPaid :one
UPDATE orders
SET is_paid = $2
WHERE id = $1
RETURNING id, name, email, tel, address, message, products, total, final_total, is_paid, create_at;
