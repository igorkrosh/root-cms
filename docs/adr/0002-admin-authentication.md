# 0002 — Admin authentication

- Status: accepted
- Date: 2026-12-01

## Context

The admin panel is a client of the API, and only users with the `admin:access`
permission may enter it. The panel and `/api` are served from the same host, so
the browser has one origin. Sessions must be revocable: a disabled user or a
revoked permission has to take effect on the next request.

## Decision

- **Opaque session tokens, not JWT.** Login creates 32 random bytes, returns them
  in the `cms_session` cookie and stores only their sha256 in `sessions`.
  Sessions can be revoked instantly (logout, user removal), nothing is trusted
  from the client, and there is no signing key to rotate.
- **Cookie:** httpOnly, `Secure`, `SameSite=Lax`, `Path=/`, 7 days. JavaScript
  never sees the token. `SameSite=Lax` blocks cross-site POSTs, and the API is
  JSON-only on the same origin, so there is no separate CSRF token.
- **Passwords:** Argon2id, 64 MiB memory, 3 iterations, 4 threads, 32-byte key,
  stored as a PHC string. The parameters are read from the stored string on
  verify, so they can be raised later without a schema change.
- **RBAC in the database:** `roles`, `permissions`, `role_permissions`,
  `user_roles`. Permissions are read on every authenticated request, so a
  revocation is immediate. The first migration seeds `admin:access` and the
  `admin` role.
- **Login requires `admin:access`:** otherwise the API answers `403 no_access`
  and creates no session. The panel still checks `/api/auth/me` in
  `SessionGate`, so a live session that lost the permission shows "No access"
  instead of silently working.
- **Throttling:** a Redis counter per client IP, 20 attempts per 15 minutes,
  then `429` with `Retry-After`. Redis is a cache: losing it only resets
  counters.
- **First admin:** created at startup from `ADMIN_EMAIL`/`ADMIN_PASSWORD` only
  while no active `admin:access` user exists.
- **Migrations:** embedded goose migrations run at startup as the schema owner;
  the runtime pool uses the non-owner application role.

## Consequences

- The backend needs both credentials at startup: the owner for migrations, the
  application role for queries. Both come from env, and the owner is never used
  to serve a request.
- A stolen cookie is a valid session until it expires or is revoked: there is no
  per-request device binding. TLS and the 7-day TTL are the limits.
- Login throttling is per client IP. A distributed attack on one account is
  slowed by Argon2id rather than by the counter; per-account counters arrive
  with the users API if they are needed.
- Expired `sessions` rows are not deleted in the background yet; the cleanup
  belongs to a worker job.
