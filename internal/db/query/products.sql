-- name: ListProducts :many
SELECT id, title, category, origin_price, price, unit, description, content,
       is_enabled, image_url, options, created_at
FROM products
WHERE is_enabled = 1
ORDER BY created_at DESC
LIMIT $1 OFFSET $2;

-- name: CountEnabledProducts :one
SELECT count(*) FROM products WHERE is_enabled = 1;

-- name: ListProductsByCategory :many
SELECT id, title, category, origin_price, price, unit, description, content,
       is_enabled, image_url, options, created_at
FROM products
WHERE is_enabled = 1 AND category = $3
ORDER BY created_at DESC
LIMIT $1 OFFSET $2;

-- name: CountEnabledProductsByCategory :one
SELECT count(*) FROM products WHERE is_enabled = 1 AND category = $1;

-- name: ListAllProducts :many
SELECT id, title, category, origin_price, price, unit, description, content,
       is_enabled, image_url, options, created_at
FROM products
WHERE is_enabled = 1
ORDER BY created_at DESC;

-- name: ListAdminProducts :many
SELECT id, title, category, origin_price, price, unit, description, content,
       is_enabled, image_url, options, created_at
FROM products
ORDER BY created_at DESC
LIMIT $1 OFFSET $2;

-- name: CountAllProducts :one
SELECT count(*) FROM products;

-- name: GetProduct :one
SELECT id, title, category, origin_price, price, unit, description, content,
       is_enabled, image_url, options, created_at
FROM products
WHERE id = $1;

-- name: CreateProduct :one
INSERT INTO products (title, category, origin_price, price, unit, description, content, is_enabled, image_url, options)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
RETURNING id, title, category, origin_price, price, unit, description, content, is_enabled, image_url, options, created_at;

-- name: UpdateProduct :one
UPDATE products
SET title = $2, category = $3, origin_price = $4, price = $5, unit = $6,
    description = $7, content = $8, is_enabled = $9, image_url = $10, options = $11
WHERE id = $1
RETURNING id, title, category, origin_price, price, unit, description, content, is_enabled, image_url, options, created_at;

-- name: DeleteProduct :exec
DELETE FROM products WHERE id = $1;
