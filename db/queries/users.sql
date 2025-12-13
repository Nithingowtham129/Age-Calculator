-- name: CreateUser :exec
insert into users(email, password, name, role, dob) values (?, ?, ?, ?, ?);

-- name: GetUserByEmail :one
select * from users where email = ?;

-- name: EmailExists :one
select exists (select 1 from users where email = ?);

-- name: UpdateUser :exec
update users set name = ?, dob = ? where id = ?;

-- name: GetUserRole :one
select role from users where id = ?;

-- name: GetAllUsers :many
select * from users limit ? offset ?;

-- name: UserExists :one
select count(1) as count from users where id = ?;

-- name: GetUserById :one
select * from users where id = ?;

-- name: DeleteById :exec
delete from users where id = ?;

-- name: UpdateAddressById :exec
insert into addresses (user_id, line1, line2, city, state, postal_code, country)
values (?, ?, ?, ?, ?, ?, ?)
on duplicate key update
  line1 = values(line1),
  line2 = values(line2),
  city  = values(city),
  state = values(state),
  postal_code = values(postal_code),
  country = values(country);