# Architecture

> **Experiment branch.** `backend/` now holds a Laravel Go application that
> replaces the Go API and the Next.js admin; the two containers are gone. It
> serves the admin panel, the API and a public renderer that renders page types
> through layouts of the site's theme; blocks are still porting.
> Sections below describe the target behaviour.

How Root CMS is put together: one entry point, one application with one binary,
Postgres as the source of truth. The content model is in
[content-model.md](content-model.md), the agent guide (`agents.md`) is planned;
decisions and their reasoning live in [adr/](adr/).

Status: Caddy, Postgres and Redis run; the Laravel Go application serves `/up`
and the admin panel: the Inertia sign-in page at `/login`, the dashboard at `/`
behind `admin:access`, sites with their domains and themes, pages with mutable versions and
explicit publishing, and the session and site/page APIs (`/api/auth/*`,
`/api/v1/*`) over framework sessions, bcrypt, database-driven permissions and a
rate limit, with the first admin created by `./app admin:bootstrap`. Page types,
their versions, typed variables, site themes with layouts and assets and file
uploads are ported; blocks, rich text, preview links and theme components are
not. A published page on a site host renders its effective type version's layout
within the site's theme (or `base`) with the title, SEO and variables.

## Containers

| Container | Role | Status |
|---|---|---|
| `caddy` | The only exposed entry point: TLS and host routing | implemented |
| `backend` | Importable Laravel Go module: REST API, host resolution, embedded Inertia admin panel, pages and public renderer, queue worker | auth, the panel, sites with themes, pages, versioned page types, embedded admin assets and extension themes implemented; blocks are next |
| `frontend` | Admin panel (Next.js); replaced by Inertia pages inside `backend/` | removed on this branch |
| `db` | Postgres 18, the source of truth | implemented |
| `redis` | Rate limits now; rendered pages and invalidation planned | implemented |

Only `caddy` publishes ports; every other service lives on the `internal`
compose network. On this branch the Laravel Go application is one binary: the
API, the Inertia admin panel and the queue worker in one process.

## Request flow

Caddy routes by `Host` and passes the header through unchanged — the backend
resolves the site from it.

```
client ──► caddy :80/:443
             ├─ http://<any>            → 308 https://<same host>:<HTTPS_PORT>
             ├─ admin.<APP_DOMAIN>      → backend (admin panel and its /api)
             └─ <any other host>        → backend (public rendering, agent API)
```

- `/api/internal/*` is answered `404` on the public side. Caddy reaches the
  internal API (`/api/internal/tls/allow`) directly at `backend:<API_PORT>`
  over the compose network, where the host router never sees it.
- `GET /healthz` is answered by Caddy itself and does not depend on upstreams.
  `GET /api/healthz` is rewritten to the backend's `/up` (Laravel Go's health
  route).
- When an upstream is unavailable (502–504) Caddy returns `503` with a
  placeholder text; other errors keep their status.
- The HTTP→HTTPS redirect is explicit (`auto_https disable_redirects`), because
  Caddy's automatic redirect loses a non-standard `HTTPS_PORT`. It is `308` so
  that a method is never downgraded to `GET`.
- The backend resolves the host against `site_domains`, then the path against
  the site's published pages. A known host with no published page is `404`; an
  unknown host is `404` before any content is loaded. Unknown `/api` paths
  return `404` with `{"code": "not_found", "message": "..."}`; `/healthz` stays
  dependency-free liveness.
- Theme assets are served by the router at `/vendor/themes/<theme>/*` from the
  selected site's code theme; the site's layouts reference them with the hashed
  `vendorAsset` helper. The embedded admin assets at `/vendor/root-cms/*` and
  extension assets at `/vendor/extensions/*` are served on every host.

## Admin authentication

The panel is Inertia pages over the same handlers the API uses: one handler
serves the browser and the agent. Inertia asks for JSON too, so the face is
`ExpectsJSON` without the `X-Inertia` header — `/api` routes and JSON clients
get the API contract, the panel gets a redirect or `422` with `errors`. Only
users with `admin:access` enter; a guest is redirected to `/login`.

1. `GET /login` renders the Inertia sign-in page and `POST /login` handles the
   form; `POST /api/auth/login` is the same handler for agents. The password is
   checked against the bcrypt hash; a user without `admin:access` gets `403`
   (or the form back with the error) and no session is created.
2. The backend sets the `cms_session` cookie (httpOnly, Secure, SameSite=Lax,
   7 days, encrypted payload) and stores the session in the `sessions` table, so
   a logout revokes it on the server.
3. Every later request carries the cookie. The framework loads the user from the
   session, and the handler reads roles and permissions from Postgres on that
   request, so a revoked permission takes effect immediately: the dashboard
   answers `403` through the Inertia error page.
4. `GET /` is the dashboard behind `admin:access`; `GET /api/auth/me` answers the
   session for agents, with the permissions as the database has them.
5. `POST /logout` ends the session and sends the browser to `/login`; the API
   face answers `204`. Both are idempotent.

Accounts are listed and edited at `/users` by a user with `users:manage`. Two
roles are predefined: `admin`, which holds every admin permission, and `user`,
a public-site account for site features such as comments with no access to the
admin panel. Administrators create accounts and change an account's email,
role, password and active state; the last active administrator cannot be
demoted or blocked, nobody can block their own account, and a new password or a
block ends that account's sessions. `/api/v1/users` exposes the same operations
to agents.

Inertia forms carry the `XSRF-TOKEN` cookie value in `X-XSRF-TOKEN`, and
`ValidateCSRFToken` runs on the web stack only — the JSON API stays token-free as
before. `m.Proxies` trusts the compose network because Caddy is the only caller:
absolute URLs come out `https` and sessions record the real client IP.

Login attempts are counted in Redis: 20 per 15 minutes per account, counted
before the password check, then `429` with `Retry-After`; a successful login
clears the count. Every `/api` error, including the framework's 401/404/body
errors, is rendered as `{code, message}` (plus `problems` for validation), so
agents can switch on the code. The first admin is created by
`./app admin:bootstrap` from `ADMIN_EMAIL`/`ADMIN_PASSWORD` while no active
`admin:access` user exists; it requires a 12-character password, promotes an
existing account with that email, and running it twice does nothing. Migrations
run as the schema owner (`./app migrate`); the server queries only as the
application role.

## Sites and tenancy

A site is created explicitly through `POST /api/v1/sites` with a name and a
primary domain; the creator must hold `site:manage`. The site, the
`site_domains` row and the creator's `memberships` row are written in one
transaction. Sites are never derived from the `Host` header, so an unknown
domain cannot become a tenant.

- `sites` is workspace metadata and has no `site_id` of its own: a user with
  `site:manage` sees every site, everyone else only the sites they are a member
  of.
- A site can be renamed, get extra domains and be deleted. The oldest domain is
  the primary one (`Site.host`); the last domain cannot be removed. Deletion is
  hard and cascades to domains, memberships and content — there is no archive,
  recovery is a database backup.
- `site_domains` and `memberships` use `FORCE ROW LEVEL SECURITY`. The
  application role sets `app.site_id`, `app.user_id`, `app.host` and
  `app.workspace` per transaction (with `SET LOCAL` inside the transaction); with
  no setting the policies match nothing. `app.host` is what makes the public
  host lookup possible without a session, and `app.workspace` is set only for
  site managers.
- The admin panel lists sites and opens one at `/sites/<id>`, where its name,
  domains and deletion are managed; all of it requires `site:manage`. Pages hang
  off the same route at `/sites/<id>/pages`, gated by membership and
  `content:write` / `content:publish` for the actions that need them; page
  types are managed at `/sites/<id>/page-types` and require `types:manage`. The panel
  shell is shared: the Inertia share sends the session's sites with every page,
  and the sidebar switcher and breadcrumbs read them without an extra request.

## Host resolution

The backend normalizes `Host` (lowercase, port stripped, trailing dot removed),
looks it up in `site_domains` and puts the site in the request context. An
unknown host is `404` from the resolver, before any site data is loaded. The
lookup runs with only `app.host` set, so the RLS policy exposes the requested
domain row and nothing else.

## Pages and rendering

A page is a site-scoped row with a path, a status and a published pointer. The
content lives in mutable, shared versions (`page_versions`) with an optimistic
`revision`; editing a version overwrites it, and forking copies it into a new
one. Publishing rolls out an explicit version; hiding keeps the pointer. The
full model is in [content-model.md](content-model.md) and
[ADR 0010](adr/0010-mutable-versions-and-page-status.md).

- The admin calls the page API: list, create, edit a selected version, fork,
  publish, roll back, hide and manage the path or the page type. A version
  carries its title, SEO, name, comment and the variables of the page type;
  the type is a site-scoped row naming a code layout and its variable keys, and
  its structure is versioned ([ADR 0015](adr/0015-page-types.md),
  [ADR 0016](adr/0016-page-type-versions.md)).
- Themes are code: directories under `backend/theme/<name>/` (embedded) and
  `EXTENSIONS_DIR/themes/<name>/`, registered in `support/themes`. A site stores
  only `sites.theme`; layouts are top-level views in the theme's `layouts/`
  directory. There is no template or script editing through the API either way.
- Rich text is sanitized on write and again before rendering; `templ.Raw` is used
  only in the reference theme. The `templ` renderer is not ported.
- The public renderer reads the selected version of a `published` page only and
  answers `404` for `draft`, `hidden` and missing paths. It renders the layout
  of the effective page type version (the page's pin or the type's active
  version, or `base`) with the version title, SEO and the type's variables.
  Scalar variables render as text or media; array variables expose their
  ordered items and each item's fields, with nested file ids resolved to URLs.
- Site hosts answer from the public renderer; only the `APP_URL` host reaches
  the panel. The renderer resolves `Host` → site → published page on every
  request.
- Version preview uses a short-lived HMAC link (`/_preview/<token>`) on the site
  host. The renderer verifies the site, page and version, and responds with
  `no-store`, `noindex` and `no-referrer`. It never enters the public path or
  cache. The decision is in [ADR 0008](adr/0008-draft-preview.md); the
  version-only target is in
  [ADR 0010](adr/0010-mutable-versions-and-page-status.md).
- Rendered-page caching is not implemented yet; the renderer reads Postgres on
  each request.

## TLS

Two sources, one Caddyfile; `BUILD_ENV` picks the mode in
`infrastructure/caddy/entrypoint.sh`.

| | dev (`BUILD_ENV=dev`) | prod (`BUILD_ENV=prod`) |
|---|---|---|
| Issuer | Caddy internal CA (`local_certs`) | ACME, `ACME_CA`, `ACME_EMAIL` |
| `admin.<APP_DOMAIN>` | internal, issued at startup | ACME, issued at startup |
| Other hosts | internal, on demand | ACME, on demand |
| Hosts of trust | `trust-caddy-ca.sh` / `.ps1` | public CA, nothing to install |
| Ports | any `HTTP_PORT`/`HTTPS_PORT` | 80 and 443 |

- `admin.<APP_DOMAIN>` is managed automatically, so the admin panel answers
  even while the backend is down.
- Every other host gets an on-demand certificate, and only after the backend
  allows it. A domain added to `site_domains` needs no Caddyfile change and no
  restart; a removed domain or site stops renewing and its certificate expires.
- Certificates live in the `caddy_data` volume. In prod it must be persistent:
  a wiped volume means re-issuing everything and hitting ACME rate limits.
  In dev `docker compose down -v` creates a new CA, so the trust script has to
  run again.
- `skip_install_trust` is set: Caddy installs its CA nowhere. The host, where
  the browser runs, gets it from the trust script; the compose healthcheck adds
  it to the caddy container's own CA bundle only, to validate the served chain.
- The internal CA signs with the host clock. A certificate issued while the
  clock runs ahead stays "not yet valid" after NTP corrects it, and new TLS
  connections fail. The intermediate lives 90 days (`pki` in the Caddyfile) and
  `infrastructure/caddy/scripts/rotate-local-ca.sh check|rotate` finds and
  reissues a broken chain while keeping the root. The host must stay on NTP.
- The compose healthcheck validates TLS, not just the listener, so a broken
  certificate shows as `unhealthy` instead of a healthy proxy that fails every
  handshake.
- Both HTTP-01 and TLS-ALPN-01 are available in prod; ports must stay 80/443.

### On-demand TLS contract

Caddy asks the backend before issuing a certificate for an unknown host:

```
GET http://backend:<API_PORT>/api/internal/tls/allow?secret=<INTERNAL_API_SECRET>&domain=<host>
2xx → issue, anything else → deny (the TLS handshake fails)
```

The secret is compared in constant time and the host is validated as a DNS name;
anything else is `400`/`403`. The endpoint is reachable only on the `internal`
network — Caddy's public routes answer `/api/internal/*` with `404`. Without the
secret Caddy could be used to issue certificates for arbitrary domains. A failed
ask fails closed: no backend, no new certificate.

The ask checks `site_domains` in both modes: a host that belongs to no site is
denied and the handshake fails. Dev and prod differ only in the certificate
issuer, not in which hosts are allowed. A removed domain stops renewing and its
certificate expires.

## Database

Postgres is the source of truth, including background jobs. The container
(`postgres:18-alpine`) keeps data in the `db_data` volume at
`/var/lib/postgresql` and publishes no port: only the `internal` network
reaches it.

Two roles, and the difference matters:

| Role | Env | Rights |
|---|---|---|
| `root_cms` | `DATABASE_USER` / `DATABASE_PASSWORD` | owns the schema, image superuser, runs goose migrations |
| `root_cms_app` | `DATABASE_APP_USER` / `DATABASE_APP_PASSWORD` | the backend's runtime role: `NOSUPERUSER NOBYPASSRLS`, owns nothing |

`infrastructure/db/init/` runs once per empty volume: extensions (`pgcrypto`,
`citext`), then the app role with `ALTER DEFAULT PRIVILEGES` for tables,
sequences and functions, so tables created later by migrations are reachable by
the app role without another grant.

RLS belongs to the backend's migrations: `ENABLE` and `FORCE ROW LEVEL
SECURITY` on every site-scoped table (`pages` and `page_versions`
included),
policies comparing `site_id` with `current_setting('app.site_id', true)`; with no
setting the policies match nothing. `site_domains` and `memberships` also compare
`app.host`, `app.user_id` and `app.workspace`, which the backend sets per
transaction (with `SET LOCAL`). A superuser connection skips
all of this silently, so the runtime pool must never use `DATABASE_USER` — that
would be an incident, not a bug.

Backups go through compose (`infrastructure/db/scripts/backup.sh`, `restore.sh`) and
land in `infrastructure/db/backups/`, which is gitignored. A restore drops
existing objects, runs in a single transaction and asks for confirmation unless
`--yes` is given. `docker compose down -v` empties the volume; the init scripts
run again on the next start.

## Cache

Redis holds per-site and per-token rate-limit counters today, and rendered pages
and cache-invalidation signals when page caching lands. It is a cache, never a source of truth: losing it
costs performance, never data, so there is no data volume and no persistence
(`save ""`, `appendonly no`). A restart empties it.

- Keys are prefixed `site:{id}:` and every purge is site-scoped — that is the
  backend's contract, the container only stores bytes.
- Rendered pages are not cached yet: the renderer reads Postgres on each request.
  Redis currently holds login rate-limit counters only. The future page key
  includes the published version id, so publishing and rollback switch keys
  without scanning for stale entries.
- `maxmemory` comes from `REDIS_MAXMEMORY` (default `256mb`), eviction is
  `allkeys-lru`: everything in the cache is rebuildable, counters carry TTLs.
- The port is not published; only the `internal` network reaches it. There is
  no password: the network is the trust boundary, and the cache holds no
  tenant data of its own.
- `bind 0.0.0.0` with `protected-mode no` is explicit because clients are
  other containers, not loopback.
- The healthcheck is `redis-cli ping`.

## Health checks

| Service | Check |
|---|---|
| `caddy` | `https://admin.<APP_DOMAIN>:<HTTPS_PORT>/healthz` → `200 {"status":"ok"}` |
| `backend` | `GET /up` inside the container; exposed as `/api/healthz` |
| `db` | `pg_isready` inside the container |
| `redis` | `redis-cli ping` inside the container |

## Extensions

The core is the Go module `github.com/igorkrosh/root-cms/backend`; a client
binary calls `cms.Run(extensions...)` and compiles Go extensions in. The
client-owned `EXTENSIONS_DIR` (mounted at `/app/extensions`) holds themes under
`themes/<name>/` and generic public assets registered under the `extensions`
namespace; a theme with the same name replaces a built-in one. The Vite/Inertia build is embedded in the
binary and served at `/vendor/root-cms/`. See
[ADR 0017](adr/0017-go-extension-package.md) and
[guides/extending.md](guides/extending.md).

## Configuration

Secrets come only from env; `.env.example` lists every key and `.env` is
gitignored. Local setup and the env table: [guides/local-dev.md](guides/local-dev.md).
Deploy and update: [guides/deploy.md](guides/deploy.md).
