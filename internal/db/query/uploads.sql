-- name: CreateUploadedImage :one
INSERT INTO uploaded_images (filename, url)
VALUES ($1, $2)
RETURNING id, filename, url, created_at;

-- name: ListUploadedImages :many
SELECT id, filename, url, created_at
FROM uploaded_images
ORDER BY created_at DESC;

-- name: GetUploadedImage :one
SELECT id, filename, url, created_at
FROM uploaded_images
WHERE id = $1;

-- name: DeleteUploadedImage :exec
DELETE FROM uploaded_images WHERE id = $1;
