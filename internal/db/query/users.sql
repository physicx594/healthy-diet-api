-- name: GetAdminByEmail :one
SELECT id, email, password_hash, created_at
FROM admin_users
WHERE email = $1;

-- name: CreateAdmin :one
INSERT INTO admin_users (email, password_hash)
VALUES ($1, $2)
RETURNING id, email, password_hash, created_at;
