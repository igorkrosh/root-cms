# 0014 — Laravel Go backend and Inertia admin panel

- Status: accepted
- Date: 2026-12-08
- Supersedes: 0005 (backend stack), 0006 (admin frontend)

## Context

The backend was a Go service built from Gin, pgx, sqlc, goose, templ, River and
Redis, and the admin panel was a separate Next.js application that called the
REST API ([0005](0005-backend-stack.md), [0006](0006-admin-frontend.md)).

The cost of that split is two deployments, two data layers and an API boundary
the panel has to mirror. Laravel Go (`go.laravel.com`, MIT, built on `net/http`)
offers routing, models, migrations, queues and Inertia in one application, which
collapses the split without changing the language.

## Decision

- One Laravel Go application in `backend/` replaces both containers: the REST
  API, the Inertia admin panel, the public renderer and the queue worker.
- The admin panel is built from Inertia pages: a handler returns props, Inertia
  renders React. The same handler answers JSON when the client asks for it, so
  agents and the MCP adapter keep a REST surface.
- Invariant 1 is restated: one implementation, two faces. Every admin action has
  exactly one handler; a second endpoint that duplicates it is a bug.
  `api/openapi.yaml` stays the contract for the agent-facing surface.
- The `templ` component library in `backend/theme/` is kept and rendered from
  the application; public page markup does not move to `html/template`.
- Tenant isolation keeps fail-closed Postgres RLS: every content query runs in
  `db.Transaction` with `SET LOCAL app.site_id` (and `app.host` / `app.user_id`
  where the policies need them), and the runtime role never owns the schema.
- Migrations move to the framework's schema API as a baseline equivalent of
  `backend/db/migrations`, RLS policies included, and stay forward-only.

## Consequences

- Laravel Go is beta (0.x): breaking changes before 1.0 are possible, and the
  framework docs ship with the module version instead of being stable.
- The database driver is the framework's own (`DATABASE_URL`); `sqlc`-generated
  code is not used by new code.
- The whole migration is an experiment branch: `main` keeps the previous
  implementation and is the fallback if the port does not hold up.

## Alternatives

- Keep the stack of 0005 and the separate panel of 0006 — rejected as the
  baseline to move away from.
- Goravel or another Laravel-shaped Go framework — rejected: no Inertia, no
  queue/workflow model, a different set of conventions.
- Laravel Go with the Next.js panel left in place — rejected: keeps the second
  deployment and the API mirroring the panel needs.
