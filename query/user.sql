-- name: FindUserByEmail :one
SELECT * FROM users
WHERE email = $1;

-- name: FindUserByID :one
SELECT id, name, email, type FROM users
WHERE id = $1;

-- name: InsertUserNormal :one
INSERT INTO users (
    id, name, email, password
) VALUES (
    $1, $2, $3, $4
)
RETURNING id, name, email, type;

-- name: InsertUserGuest :one
INSERT INTO users (
    id, name, email, password, type
) VALUES (
    $1, $2, $3, $4, $5
)
RETURNING id, name, email, type;

-- name: UpdateUserName :exec
UPDATE users SET name = $1 WHERE id = $2 RETURNING id, name, email;

-- name: DeleteUser :exec
DELETE FROM users WHERE id = $1;

-- name: DeleteUserGuest :exec
DELETE FROM users WHERE type = $1;