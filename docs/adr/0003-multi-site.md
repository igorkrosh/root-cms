# 0003 — Multi-site: shared schema, memberships and RLS

- Status: accepted
- Date: 2026-12-02

## Context

One instance serves many sites. Content must be isolated by site even when the
caller is an agent, an unknown `Host` must not leak site data, and the admin
panel must list the sites a user can work on. Caddy needs to know which custom
domains may receive a certificate before any session exists. Moving to a
database or schema per site would multiply migrations and make the admin a
cross-database router.

## Decision

- **One database, `site_id` on content.** Sites are rows in `sites`; the
  primary domain lives in `site_domains`, with `host` as the primary key. A site
  is created explicitly with its first domain and the creator's membership in
  one transaction. Sites are never derived from the `Host` header.
- **`sites` is workspace metadata, not site-scoped.** It carries no `site_id`,
  so it has no RLS. Reads filter explicitly: a user with `site:manage` sees every
  site, everyone else only sites from their `memberships`.
- **RLS on `site_domains` and `memberships`.** Both are `ENABLE` and `FORCE ROW
  LEVEL SECURITY`; the runtime role is not the owner and cannot bypass them. The
  policies compare `site_id` with `app.site_id`, `user_id` with `app.user_id`,
  and fail closed when a setting is missing.
- **`app.host` for the public lookup.** Host resolution and Caddy's on-demand
  TLS ask run without a session. Setting `app.host` lets the policies expose
  exactly the requested domain row, so the lookup works and nothing else does.
  The alternative — a `SECURITY DEFINER` function — adds a broader bypass
  surface for one query.
- **`app.workspace` for site managers.** A request whose principal holds
  `site:manage` sets `app.workspace=on`, which allows cross-site reads of
  domains and memberships. Domains are public data by definition, so the flag
  does not widen what an unauthenticated user could learn.
- **Membership plus permission.** Being a member decides which sites a user
  sees; the permission for the action (`site:manage`, later `content:write`)
  decides what they may do. Creating a site requires `site:manage` and also
  grants the creator a membership, so access survives losing the permission.
- **TLS ask checks `site_domains` in every mode.** Dev no longer allows
  arbitrary hosts: both modes issue certificates only for registered domains. A
  failed lookup denies the handshake.
- **Settings are transaction-local.** `internal/shared/database.WithScope`
  applies them with `set_config(..., true)`, so a pooled connection never leaks
  a scope to the next request.

## Consequences

- Every content table that follows repeats the `site_domains` pattern: a
  `site_id` column, `FORCE ROW LEVEL SECURITY` and a policy on `app.site_id`.
  Multi-statement writes run inside one `WithScope` transaction.
- The public renderer resolves the host before reading content; an unknown host
  is a `404` with no database work beyond the domain lookup.
- Workspace admins can read every domain; that is intended and limited to
  `site:manage`.
- A membership row is tenant data: a user cannot list other users' memberships,
  and no endpoint exposes them yet.

## Alternatives

- **Database or schema per site:** stronger isolation, but migrations, backups
  and the admin become per-tenant operations; rejected for this stage.
- **No RLS, rely on query filters:** one missing `WHERE site_id` would leak
  across tenants; rejected by the invariant that RLS fails closed.
- **Auto-create a site from an unknown `Host`:** turns any DNS name into a
  tenant and an attack surface; rejected.
- **Store domains outside Postgres (Caddy config, Redis):** the database is the
  source of truth for which hosts exist; rejected.
