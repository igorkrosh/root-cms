# AGENTS.md — Backend

## What it is

The Laravel Go application that replaces the Go API and the Next.js admin panel
on this branch. One binary serves the REST API, the Inertia admin panel, the
public renderer and the queue worker.

Framework: `go.laravel.com` (MIT), built on `net/http`. Its version-matched
Markdown documentation is in the Go module cache
(`$(go env GOMODCACHE)/go.laravel.com@<version>/docs`); read it instead of
guessing an API.

## Status

Scaffold only: `laravel new --go` output, unchanged, plus the repository wiring
(Dockerfile, compose service, Caddy, env). It serves the starter welcome page at
`/`, answers `/up`, and its two starter tests pass. No Root CMS code is written
yet.

Kept from `main`, not compiled:

- `theme/` — the `templ` component library; ported with the renderer.
- `db/migrations/` — the schema and its RLS policies; ported to
  `database/migrations/`.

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
| Migrations | `./app migrate` |
| List routes | `laravel route:list` |
| Containers | `docker compose up -d --build backend` (from the repository root) |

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
