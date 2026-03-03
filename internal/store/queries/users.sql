-- name: CreateUser :one
INSERT INTO users (
    name,
    phone_number,
    email,
    password_hash,
    role,
    activation_code,
    activation_code_expires_at
) VALUES (
    $1, $2, $3, $4, $5, $6, $7
) RETURNING *;

-- name: GetUserByEmail :one
SELECT * FROM users WHERE email = $1;

-- name: GetUserByPhoneNumber :one
SELECT * FROM users WHERE phone_number = $1;

-- name: GetUserByIdentifier :one
SELECT * FROM users WHERE email = $1 OR phone_number = $1;

-- name: GetUserByActivationCode :one
SELECT * FROM users WHERE activation_code = $1 AND is_active = FALSE;

-- name: ActivateUser :exec
UPDATE users
SET 
    is_active = TRUE,
    activation_code = NULL,
    activation_code_expires_at = NULL,
    updated_at = CURRENT_TIMESTAMP
WHERE id = $1;

-- name: UpdateActivationCode :exec
UPDATE users
SET
    activation_code = $2,
    activation_code_expires_at = $3,
    updated_at = CURRENT_TIMESTAMP
WHERE id = $1;
