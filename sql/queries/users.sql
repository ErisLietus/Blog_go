-- name: CreateUser :one
INSERT INTO users (id, created_at, updated_at, name)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: GetUser :one
Select * from users
where   name = $1;

-- name: ResetUsers :exec
DELETE FROM users; 

-- name: GetUsers :many
Select * from users; 

-- name: GetUserByID :one
select * from users
where $1 = id;