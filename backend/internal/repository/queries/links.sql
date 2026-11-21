-- name: CreateLink :one
INSERT INTO links (code, long_url, expires_at)
VALUES ($1, $2, $3)
RETURNING *;

-- name: GetLinkByCode :one
SELECT * FROM links
WHERE code = $1
  AND (expires_at IS NULL OR expires_at > now());