# AGENTS.md — Backend

## What it is

The Laravel Go application that replaces the Go API and the Next.js admin panel
on this branch. One binary serves the REST API, the Inertia admin panel, the
public renderer and the queue worker.

Framework: `go.laravel.com` (MIT), built on `net/http`. Its version-matched
Markdown documentation ships in the module: read it through the
`writing-laravel-go-apps` skill and its script, run from `backend/`:

```bash
../.agents/skills/writing-laravel-go-apps/scripts/docs-path.sh
```

Never guess a framework API from Laravel PHP or another Go framework. The skills
under `.agents/skills/` are written for a plain Laravel application: the rules in
this file win wherever they differ. Laravel Boost and its MCP server are PHP
only; Laravel Go has no MCP server, the bundled docs and skills are the
replacement.

## Status

The scaffold plus the admin user domain: `users`, `roles`, `permissions`,
`user_roles`, `role_permissions` and `sessions` are migrated, and
`/api/auth/login`, `/api/auth/logout` and `/api/auth/me` work over the
framework's session middleware with database-driven permissions, a rate limit
and the first admin created by `./app admin:bootstrap`. The starter welcome page
is still the only page.

Kept from `main`, not compiled:

- `theme/` — the `templ` component library; ported with the renderer.
- `db/migrations/` — the schema and its RLS policies; the auth tables are
  ported, the rest is next.

The previous implementation is on `main` and in this branch's history.

## Layout

- `main.go` → `laravel.Run(bootstrap.Options())`.
- `bootstrap/app.go` — routes, middleware, drivers, migrations, commands,
  services.
- `routes/` — `web.go`, `api.go`, `channels.go`.
- `handlers/`, `models/`, `jobs/`, `listeners/`, `events/`, `services/` — plain
  Go packages the framework discovers through `bootstrap`.
- `database/` — migrations, factories, seeders, schema dumps.
- `resources/` — `js/` (React pages), `css/`, `views/` (Go templates, embedded
  through `resources/resources.go`).
- `tests/` — `tests.New(t)` sends a request through the real routes and
  middleware.

## Commands

Run from `backend/`:

| Task | Command |
|---|---|
| Build assets | `npm install && npm run build` |
| Build the binary | `go build -o app .` |
| Tests | `go test ./...` (needs `DATABASE_URL`; tests create `laravel_test_<n>`) |
| Dev server, queue, Vite | `laravel dev` |
| Migrations | `./app migrate` (as the schema owner, outside the default container env) |
| First admin | `./app admin:bootstrap` |
| List routes | `laravel route:list` |
| Containers | `docker compose up -d --build backend` (from the repository root) |

Migrations and the bootstrap run as the owner from the repository root:

```bash
docker compose run --rm -e DATABASE_URL="postgres://$DATABASE_USER:$DATABASE_PASSWORD@db:5432/$DATABASE_NAME?sslmode=disable" backend ./app migrate --force
docker compose run --rm backend ./app admin:bootstrap
```

## Authentication

- The framework's `auth.Session[models.User]` middleware runs on the web and the
  API stacks: `/api` reuses the web cookie and session stack (CSRF stays
  web-only, as on main, where the JSON API never carried a token).
- `models.Users` embeds `auth.ModelUsers` and hides inactive accounts; the
  framework's password hashing (bcrypt) writes `users.password`.
- Permissions live in Postgres (`users` → `user_roles` → `role_permissions` →
  `permissions`) and are read on every request; the panel follows a revoked
  permission without a re-login.
- `handlers/auth` owns the contract: 400/401/403/429 shapes, `Cache-Control:
  no-store`, the 20-per-15-minute login limit per IP, and the constant-time
  behaviour for an unknown email.
- Sessions are rows in `sessions` (framework database driver); the cookie is
  `cms_session`, Secure, SameSite=Lax, 7 days.
- `ADMIN_EMAIL`/`ADMIN_PASSWORD` are read from the process environment by
  `admin:bootstrap`; it creates an admin only while none is active.

The module is always named `app`; own packages import as `app/...`.

## Rules

Root invariants still apply; where the framework changes them, the replacement
is written into this file in the same commit.

- Tenant isolation: every content query runs through `db.Transaction` with
  `SET LOCAL app.site_id` (and `app.host` / `app.user_id` where the policies
  need them); the runtime role is never the schema owner. A query without the
  scope is an incident.
- Content is data: nothing in the database is compiled or interpreted.
- Explicit publishing, attribution, sanitized HTML and forward-only migrations
  are unchanged; migrations run as the owner (`./app migrate`), the server runs
  as `DATABASE_APP_USER`.
- One implementation, two faces: every admin action goes through one handler;
  Inertia answers the browser and JSON answers agents. A second endpoint for the
  same action is a bug.
- The REST contract stays `api/openapi.yaml`; generated types land in `backend/`.
- Secrets only from env.
