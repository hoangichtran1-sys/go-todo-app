-- name: FindAllTodos :many
SELECT * FROM todos
WHERE user_id = $1
ORDER BY created_at;

-- name: FindTodoByID :one
SELECT * FROM todos
WHERE user_id = $1 AND id = $2;

-- name: InsertTodo :one
INSERT INTO todos (
    id, user_id, title, description, completed
) VALUES (
    $1,
    $2,
    $3,
    sqlc.narg('description'),
    COALESCE(sqlc.narg('completed'), FALSE)::boolean
)
RETURNING *;

-- name: UpdateTodo :exec
UPDATE todos 
SET 
    title = COALESCE(sqlc.narg('title'), title)::varchar(50),
    description = CASE
        WHEN sqlc.arg('update_description')::boolean THEN sqlc.narg('description')
        ELSE description
    END,
    completed = COALESCE(sqlc.narg('completed'), completed)::boolean,
    updated_at = now()
WHERE id = $1 AND user_id = $2 RETURNING *;

-- name: DeleteTodo :exec
DELETE FROM todos WHERE id = $1 AND user_id = $2;
 