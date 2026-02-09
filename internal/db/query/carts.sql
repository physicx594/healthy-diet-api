-- name: AddCartItem :one
INSERT INTO cart_items (session_id, product_id, qty)
VALUES ($1, $2, $3)
ON CONFLICT (session_id, product_id)
DO UPDATE SET qty = cart_items.qty + EXCLUDED.qty
RETURNING id, session_id, product_id, qty, created_at;

-- name: UpdateCartItemQty :one
UPDATE cart_items
SET qty = $2
WHERE id = $1
RETURNING id, session_id, product_id, qty, created_at;

-- name: DeleteCartItem :exec
DELETE FROM cart_items WHERE id = $1;

-- name: ClearCart :exec
DELETE FROM cart_items WHERE session_id = $1;

-- name: ListCartItems :many
SELECT ci.id, ci.session_id, ci.product_id, ci.qty, ci.created_at,
       p.id AS product_id_2, p.title, p.category, p.origin_price, p.price,
       p.unit, p.description, p.content, p.is_enabled, p.image_url, p.options
FROM cart_items ci
JOIN products p ON ci.product_id = p.id
WHERE ci.session_id = $1
ORDER BY ci.created_at ASC;

-- name: GetCartItem :one
SELECT id, session_id, product_id, qty, created_at
FROM cart_items
WHERE id = $1;
