-- name: GetUserByEmail :one
SELECT id, email, password_hash, is_active, created_at FROM users WHERE email = $1;

-- name: CreateUser :one
INSERT INTO users (email, password_hash) VALUES ($1, $2)
RETURNING id, email, password_hash, is_active, created_at;

-- name: GetRoleByName :one
SELECT id, name, description FROM roles WHERE name = $1;

-- name: AddUserRole :exec
INSERT INTO user_roles (user_id, role_id) VALUES ($1, $2) ON CONFLICT DO NOTHING;

-- name: ListPermissionsForUser :many
SELECT p.name
FROM permissions p
JOIN role_permissions rp ON rp.permission_id = p.id
JOIN user_roles ur ON ur.role_id = rp.role_id
WHERE ur.user_id = $1
ORDER BY p.name;

-- name: CountActiveAdmins :one
SELECT count(*)
FROM users u
JOIN user_roles ur ON ur.user_id = u.id
JOIN role_permissions rp ON rp.role_id = ur.role_id
JOIN permissions p ON p.id = rp.permission_id
WHERE u.is_active AND p.name = 'admin:access';

-- name: CreateSession :exec
INSERT INTO sessions (user_id, token_hash, expires_at, ip, user_agent)
VALUES ($1, $2, $3, $4, $5);

-- name: GetSessionUser :one
SELECT u.id, u.email, u.password_hash, u.is_active, u.created_at, s.expires_at
FROM sessions s
JOIN users u ON u.id = s.user_id
WHERE s.token_hash = $1 AND s.expires_at > now() AND u.is_active;

-- name: DeleteSession :exec
DELETE FROM sessions WHERE token_hash = $1;
