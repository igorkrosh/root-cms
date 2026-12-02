# 0005 — Backend stack

- Status: accepted
- Date: 2026-12-01

## Context

The backend is one Go binary in three roles: the HTTP API, background jobs and
the MCP adapter. It serves public pages, the admin API and agents; every content
query is tenant-scoped through RLS, the contract is fixed in
`api/openapi.yaml`, and content is data, never code, so markup and components
must be compiled into the image. The stack has to keep SQL visible, make drift
between SQL, JSON and Go impossible to miss, and avoid infrastructure that
duplicates Postgres.

## Decision

- **Go 1.27, one module, one image.** `cmd/api`, `cmd/worker` and `cmd/mcp` are
  commands of the same module and image; they differ only by the command they
  run. Features are packages that know nothing of each other's HTTP, and
  wiring happens in `cmd/`.
- **Gin for HTTP.** A small router with a middleware chain and JSON binding.
  oapi-codegen's strict `gin-server` output mounts once in `cmd/api`, so
  handlers implement the generated interface instead of hand-written routes.
- **pgx/v5 directly, no ORM.** Queries stay SQL; the tenant scope is a
  transaction-local `set_config`, which an ORM would hide behind its own
  session handling. Row structs come from sqlc, not reflection.
- **sqlc generates the query layer.** SQL in `db/queries`, schema from
  `db/migrations`, output in `internal/shared/sqlc` with pgx/v5 and explicit
  `uuid` and `timestamptz` overrides. Generated code is committed and must be
  reproducible.
- **goose applies embedded migrations at startup.** The schema lives in
  `db/migrations` and ships inside the binary; startup connects as the schema
  owner, then the runtime pool opens as the application role. Migrations are
  forward-only: an applied one is never edited.
- **The OpenAPI contract generates the server.** `api/openapi.yaml` is the only
  contract and handler signatures come from oapi-codegen. A route that is not
  in the spec does not exist.
- **Redis is only a cache.** go-redis holds rendered pages, rate-limit counters
  and invalidation signals; no persistence and no source of truth. Losing
  Redis costs performance, never data.
- **river on Postgres runs jobs.** Jobs are rows in the same database, with
  retries and locking; there is no second broker to operate, back up or
  monitor.
- **templ renders components.** Typed props and compile-time markup; no
  runtime template evaluation, and `templ.Raw` is allowed only in the rich text
  component, on sanitized input.
- **Configuration comes from env.** No config files and no defaults for
  secrets.

## Consequences

- Two generated layers (sqlc, oapi) live in the repository. Regenerating with
  the pinned versions must produce no diff; a stale file is a review blocker.
- Migrations run before the pool opens, so a failed migration stops startup.
  Applying them once per deployment is part of the deploy, not a per-replica
  task.
- No ORM means SQL is hand-written; sqlc checks its shape against the schema,
  not its meaning.
- `worker` and `mcp` share the image but not memory: state lives in Postgres
  and Redis only. Only `cmd/api` is built today; the other commands and their
  dependencies (river, templ) arrive with their features.
- The runtime DSN must use `DATABASE_APP_USER`. A superuser pool would bypass
  RLS silently, which is an incident rather than a bug.

## Alternatives

- **GORM or ent:** hides the SQL and the RLS session settings, and tenant scope
  becomes implicit; rejected.
- **`database/sql` with hand-written scans:** sqlc removes the scan boilerplate
  without hiding the query; rejected as unnecessary work.
- **A separate migration tool or container:** goose embeds into the binary and
  runs on startup; another binary adds a deploy step and a version to track.
- **`html/template`:** parses at runtime and has no typed props for blocks;
  rejected against "components are code".
- **chi, echo, fiber or the standard library:** all viable; Gin is kept for its
  middleware and oapi-codegen's gin server, not for features the others lack.
- **asynq, SQS or another job queue:** a second broker for jobs that Postgres
  already stores; rejected.
- **Redis as the session store:** sessions live in Postgres so revocation is
  immediate and Redis stays disposable; rejected.
