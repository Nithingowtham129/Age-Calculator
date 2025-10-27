-- name: CreateUser :execresult
insert into users (name, dob) values (?, ?);

-- name: GetUserByID :one
select id, name, dob from users where id = ?;

-- name: GetAllUsers :many
select * from users;

-- name: UpdateUser :execresult
update users set name = ?, dob = ? where id = ?;