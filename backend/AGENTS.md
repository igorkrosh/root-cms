# AGENTS.md — Root CMS Backend (Go)

## What it is

API and public renderer of Root CMS. Multi-site: every content row belongs to a
site. Public pages are rendered server-side from structured content; the same
binary serves the admin API and the agent API, and a second role runs background
jobs. Stack: Go 1.27 + Gin + pgx + sqlc + goose + templ + river + Redis.
API: REST/JSON, contract in `api/openapi.yaml`. Module: `root-cms`.

Status: `cmd/api` runs with embedded goose migrations, sqlc queries and
generated OpenAPI stubs. Admin authentication works: users, roles,
permissions, sessions, login/logout/me and the bootstrap of the first admin.
Sites work: creation with a primary domain, the site list for the session,
membership, RLS-scoped reads, renaming, extra domains, deletion, public host
resolution and the on-demand TLS ask against `site_domains`. Pages work:
personal drafts with autosave, explicit immutable versions, publish anchors and
rollback, block validation against the built-in `hero` and `rich_text`
components, component discovery with JSON Schema, and a public renderer that
serves the published version at the page path. Drafts and versions can be
previewed through short-lived signed links without publishing. `/healthz` is
there too. Media, patterns, locales, the agent API, river and
`cmd/worker`/`cmd/mcp` are planned; this file describes their target state.

## Target structure

Feature-first: code is grouped by feature, and technical layers (HTTP, logic,
repository) live inside the feature. Shared infrastructure is in
`shared/`.

```
backend/
├── cmd/
│   ├── api/            # HTTP server: composition root, wiring, startup
│   ├── worker/         # background jobs: river registration and handlers
│   └── mcp/            # MCP adapter: thin client over the REST API
├── internal/
│   ├── site/           # feature: sites, domains, memberships
│   ├── page/           # feature: pages, personal drafts, versions
│   ├── content/        # feature: block registry, validation, JSON Schema, patterns
│   ├── media/          # feature: uploads, image metadata, asset paths
│   ├── render/         # feature: host resolution, page assembly, sitemap, feeds
│   ├── user/           # feature: users, roles, permissions
│   ├── auth/           # feature: admin sessions, agent tokens, scopes
│   ├── agent/          # feature: audit log, idempotency, MCP-facing helpers
│   └── shared/
│       ├── config/     # env loading and validation
│       ├── database/   # pgx pool, tenant-scoped transactions, goose
│       ├── sqlc/       # generated sqlc code — DO NOT edit by hand
│       ├── oapi/       # generated OpenAPI server stubs — DO NOT edit by hand
│       ├── httpx/      # router, middleware, error responses
│       ├── jobs/       # river client and job registration
│       ├── cache/      # Redis client, site-prefixed keys, invalidation
│       └── logging/    # structured logs (slog)
├── theme/
│   ├── registry.go     # explicit list of available components
│   ├── layouts/        # page layouts per theme
│   ├── components/     # one directory per component
│   │   └── hero/
│   │       ├── props.go        # Props struct + Validate
│   │       ├── hero.templ      # markup
│   │       └── hero_test.go    # snapshot + schema test
│   └── theme.css       # design tokens of the built-in theme
├── db/
│   ├── embed.go        # //go:embed migrations — the image is self-contained
│   ├── queries/        # sqlc SQL, grouped by feature
│   └── migrations/     # goose migrations, applied at startup
├── Dockerfile
├── .dockerignore
├── sqlc.yaml
├── oapi-codegen.yaml
├── .golangci.yml       # linter + depguard (dependency direction)
└── go.mod
```

`api`, `worker` and `mcp` are built from one image and run as different
commands.

Inside a feature: `model.go` (domain), `service.go` (logic, no HTTP),
`repository.go` (over sqlc), `handler.go` (the generated contract). Route
registration is one generated mount in `cmd/api`; features do not register
themselves, so the session middleware and error handling stay in one place.

## Feature boundaries

Features form levels; dependencies point strictly down and the graph is acyclic.

| Level | Packages | Responsibility |
|---|---|---|
| 0 — base | `site`, `page`, `media`, `user` | Domain, business logic, HTTP and repository of the feature |
| 1 — overlays | `content`, `auth`, `agent` | Logic over base features: block registry and validation, sessions and tokens, audit and idempotency |
| 2 — orchestrator | `render` | Host → site → published page → components → HTML |
| Components | `theme` | Compile-time component library imported by `content` and `render` |
| Platform | `shared` | config, database, sqlc, oapi, httpx, jobs, cache, logging |

Rules:

- Imports between features only downward, and only through a feature's public
  contract: domain types and the service interface. Handlers and repositories
  stay private; features call a service, never HTTP.
- Importing upward, or between features on the same level, is forbidden. If an
  ID is enough, reference the entity by ID instead of importing the package.
- A callback from a lower feature to an overlay goes through a port: the
  consumer declares the interface, `cmd/` injects the implementation.
- Cross-feature writes in one transaction share the common `Querier`; the
  initiator of the scenario owns the transaction.
- Wiring happens only in `cmd/`. No globals, no `init()`.
- Dependency direction is enforced by `golangci-lint` (`depguard`).

## Content model

- A page is an ordered list of blocks: `{"id": "...", "type": "hero",
  "props": {...}}`. Blocks carry no markup; `props` are data.
- Every component declares a `Props` struct with `json` tags in
  `theme/components/<type>/props.go`. `invopop/jsonschema` derives the JSON
  Schema from it at startup; the schema is served by `GET /api/v1/components`
  and used by the admin to render forms. The struct is the only source of
  truth — no hand-written schema files.
- Unknown `type` or invalid `props` → `422` with a JSON Pointer per problem.
- `pages`: `site_id`, `path`, `created_by`, `published_version_id`, timestamps.
  The path is normalized, unique per site and must not collide with `/api`,
  `/assets`, `/_`, `/healthz`, `/sitemap.xml` or `/robots.txt`. A page's public
  output is defined by the published version alone. The API exposes the page
  creator, with the user's email, for the admin list. Locale and locale-prefixed
  URLs are planned, not implemented.
- `page_drafts` are personal and mutable: one row per `(page_id, author_id)`,
  with `draft_version` for optimistic locking, `base_version_id`, title, SEO and
  blocks. Autosave and Save overwrite the caller's row; a stale `draft_version`
  is `409 draft_conflict`. Users never read or edit another user's draft.
- `page_versions` are immutable: insert only, never update. A version stores the
  full block list, title, SEO, author, `actor_kind`, message and `published_at`.
  Versions are created explicitly, by publishing a draft, or when resolving a
  same-user draft conflict; publishing an unchanged draft reuses the current
  published version.
- Publishing and rollback move `published_version_id`; unpublishing (hiding)
  clears it. A version that was published before needs explicit confirmation to
  be deleted; the current published version cannot be deleted. The render cache,
  when it lands, is keyed by the published version. No content is copied on
  publish, so rollback is instant.
- Patterns are saved reusable block compositions (`site_id`, `name`, `blocks`,
  defaults). They are data; instantiating a pattern writes blocks into the page.
- Rich text is sanitized on write with a bluemonday allowlist: no `<script>`,
  no `on*` attributes, no `javascript:` URLs, no inline styles. It is sanitized
  again before rendering; `templ.Raw` exists only in
  `theme/components/richtext` and receives sanitized input only.
- Per-site styling is `sites.theme` (built-in theme name) plus
  `sites.custom_css` (tokens and overrides). No `@import` and no external
  `url()` in custom CSS.
- There is no template editing through the API. A new component is a code
  change: `props.go`, `<name>.templ`, a test, registration, `templ generate`,
  pull request.

## Rendering and themes

- `theme/registry.go` lists components explicitly; no reflection or directory
  scanning at runtime.
- A component is registered once, next to its directory, with the component
  function and its props type. Registration is compile-time checked.
- `templ.Raw` is allowed only in `theme/components/richtext`; anything else that
  emits raw HTML is a review blocker.
- Rendered HTML is not cached yet; the renderer reads Postgres on each request.
  When caching lands it is keyed by site, path and published version
  (`site:{id}:page:{path}:{version}`), so publishing and rollback switch keys
  without a purge.
- Draft preview uses a short-lived HMAC token (`PREVIEW_SECRET`, `PREVIEW_TTL`)
  at `/_preview/<token>` on the site host. The token carries site, page and
  either a draft or a version, plus expiry; a foreign site, expired or tampered
  token is `404`. The
  response is `Cache-Control: no-store`, `X-Robots-Tag: noindex, nofollow` and
  `Referrer-Policy: no-referrer`, and it never enters the public cache.
- `sitemap.xml` and `robots.txt` are per site; feeds come later.
- Error pages (404, 500) use the site's theme. An unknown host returns 404 from
  the host resolver, before any site data is loaded.

## Multi-site and tenancy

- Host resolution normalizes the `Host` header (lowercase, port stripped,
  trailing dot removed), looks it up in `site_domains.host`, and puts the site in
  the request context. Unknown host → 404. The lookup runs with only `app.host`
  set, so RLS exposes exactly the requested domain row.
- On-demand TLS: Caddy asks `GET /api/internal/tls/allow?secret=…&domain=…`
  (`site.TLSPermission`). A host that belongs to no site is denied and the
  handshake fails, in dev and prod alike; a failed lookup also denies. The admin
  host is managed by Caddy directly and never goes through the ask.
- Every repository call runs inside `database.WithScope`, which sets
  `app.site_id`, `app.user_id`, `app.host` and `app.workspace` for one
  transaction. The scope is the only way content queries are tenant-filtered;
  there is no "all sites" content query outside platform administration.
- A site is created with its first domain and the creator's membership. Extra
  domains are rows in `site_domains`; the oldest one is primary and is what
  `Site.host` returns. A site keeps at least one domain; removal locks the rows
  so two removals cannot empty it.
- Deleting a site is hard: domains, memberships and later content cascade, and
  there is no archive. Only `site:manage` can rename, delete or manage domains,
  including listing them.
- `sites` is workspace metadata and has no `site_id`: it is not site-scoped, and
  access is filtered in the query by membership or `site:manage`.
- RLS is enabled on every site-scoped table (`pages`, `page_drafts`,
  `page_versions`, `patterns`, `media`, `site_domains`, `memberships`,
  `api_tokens`, `audit_log`). Policies compare `site_id` with
  `current_setting('app.site_id', true)::uuid`; when the setting is missing the
  policy matches nothing. `site_domains` also allows the requested `app.host`
  (public resolution and TLS) and `app.workspace=on` (site managers);
  `memberships` also allows `app.user_id`. `internal/shared/database` sets the
  settings per transaction and never needs to reset a connection.
- Platform tables (`users`, `sessions`, `roles`, `permissions`) are not
  site-scoped.
- Cache keys are prefixed `site:{id}:`; uploads live under
  `uploads/<site_id>/`. Cache invalidation is always site-scoped.
- Rate limits exist per site and per API token (Redis counters), so one site
  cannot exhaust the instance.
- Site export/import as JSON is planned; it must refuse to cross site
  boundaries.

## Agent API

- All REST routes live under `/api/v1`. The contract is `api/openapi.yaml`:
  edit the spec first, then generate. Handlers implement the generated
  interface, so the spec cannot drift from the code.
- `GET /api/v1/components` is component discovery: type, title, JSON Schema and
  an example. An agent must be able to build a valid page from this endpoint
  alone.
- Errors are machine-readable: `{"code": "...", "message": "...",
  "pointer": "/blocks/2/props/heading"}`. Validation returns every problem, not
  the first one.
- Mutating POSTs accept `Idempotency-Key`. Keys are stored per site with a
  request hash; a replay returns the original response instead of performing the
  mutation twice.
- Every mutation writes an audit row in the same transaction: site, actor,
  `actor_kind`, token, action, entity, entity ID, request ID, IP.
- The MCP adapter (`cmd/mcp`) exposes tools over the same REST API with a token.
  It never talks to the database and duplicates no business logic.
- Token scopes: `read`, `write`, `publish`, `admin`. A token is bound to one site
  unless it is explicitly global. Only the sha256 of a token is stored.
- Pagination everywhere: `limit`/`offset`, response carries `total`.

## Authentication and permissions

- Admin: httpOnly cookie `cms_session` (opaque token, sha256 in `sessions`),
  Argon2id passwords, rate-limited login.
- Session cookie: 32 random bytes, `Secure`, `SameSite=Lax`, `Path=/`, 7 days.
  Logout deletes the row and clears the cookie; the cookie never reaches JS.
- Argon2id parameters: 64 MiB memory, 3 iterations, 4 threads, 32-byte key.
- Login: `POST /api/auth/login` → `200` + cookie; `401 invalid_credentials`;
  `403 no_access` when the user has no `admin:access` (no session is created);
  `429 too_many_attempts` with `Retry-After` (Redis counter, 20 attempts per 15
  minutes per client IP). `GET /api/auth/me` reads permissions from the database
  on every request; `POST /api/auth/logout` is idempotent.
- Agents: `Authorization: Bearer <token>`, scope check plus site membership
  check.
- RBAC: `roles`, `permissions`, `role_permissions`, `user_roles`; permission
  names are `<resource>:<action>`. Migration `0001` seeds `admin:access` and the
  `admin` role.
- Permissions: `admin:access` (enter the admin), `site:manage`,
  `content:write`, `content:publish`, `media:manage`, `tokens:manage`,
  `users:manage`.
- Access to a site requires membership and the permission for the action; a
  superadmin sees all sites but still acts explicitly per site.
- Anti-lockout rules mirror the sibling project: you cannot remove your own
  admin access, and the system cannot be left without an active `admin:access`
  user → `409 self_protected` / `409 last_admin` (arrives with the users API).
- Bootstrap of the first admin from `ADMIN_EMAIL`/`ADMIN_PASSWORD` runs only
  when no active `admin:access` user exists. Changing the variables later has no
  effect.
- Roles and permissions are read from the database on every protected request;
  a token or session carries only identity.
- Migrations run at startup as the schema owner (`DATABASE_USER`); the runtime
  pool connects as `DATABASE_APP_USER` and never owns the schema.

## Commands (from backend/)

| Task | Command |
|---|---|
| Build | `go build ./...` |
| Tests | `go test ./...` |
| Tests with race detector | `go test -race ./...` |
| Integration tests | `go test -tags integration ./...` |
| Linter | `golangci-lint run` |
| Format | `gofmt -w .` |
| Generate OpenAPI stubs | `go generate ./...` |
| Generate from SQL | `docker run --rm -v "$PWD":/src -w /src sqlc/sqlc:1.31.1 generate` |
| Generate templates | `templ generate` |
| Migrations up/down | `goose up` / `goose down` (the app applies them at startup) |

When Go is not installed on the host, run these in the build image:
`docker run --rm -v "$PWD":/src -w /src golang:1.27.4-alpine <command>` with the
matching `go` invocation. `sqlc` and `oapi-codegen` versions are pinned by the
Docker tag and the `go:generate` directive.

## Image and runtime

- `backend/Dockerfile` — multi-stage: build on `golang:1.27.4-alpine`, run on
  `alpine:3.24` as a non-root user.
- API port — `API_PORT` (default `8080`); Caddy uses the same value upstream.
- Liveness — `GET /healthz` → `200 {"status":"ok"}`, exposed through Caddy as
  `/api/healthz`.
- Application routes are mounted under `/api`; Caddy preserves that prefix.
- `cmd/api` and `cmd/worker` come from one image; the worker runs river jobs on
  Postgres.
- Build and run: `docker compose up --build backend` (from the repository root).

## Conventions

- Wrap errors: `fmt.Errorf("publishing page: %w", err)`.
- `context.Context` is the first argument and is passed down to the database.
- SQL lives only in `db/queries/` and is parameterized; never concatenate.
- Change the schema or queries → run `sqlc generate` and commit the result.
- Never edit `internal/shared/sqlc/` or `internal/shared/oapi/` by hand.
- Migrations only add new files, with a working `down`.
- Secrets only from env; validated at startup (`internal/shared/config`).
- Sanitize at the trust boundary: on write for content, on render for anything
  that bypasses the escaper.
- Do not call the renderer from handlers; publishing moves the published pointer
  and the renderer reads the version that pointer selects.

## Testing

- Unit tests: standard `testing` + `testify` (`require`/`assert`).
- Integration tests: `//go:build integration`, against the compose Postgres as
  the application role. They read `TEST_DATABASE_DSN` and skip when it is unset;
  the schema must already be migrated. Run them from a `golang:1.27.4-alpine`
  container on the compose network, for example:
  `docker run --rm --network root-cms_internal -v "$PWD":/src -w /src -e
  TEST_DATABASE_DSN="postgres://$DATABASE_APP_USER:$DATABASE_APP_PASSWORD@db:5432/$DATABASE_NAME?sslmode=disable"
  golang:1.27.4-alpine go test -tags integration ./...`.
  `testcontainers-go` is the target once the suite grows.
- Mandatory coverage:
  - tenant isolation — two sites, one query, only own rows;
  - site management — domain add/remove, the last domain is refused, deleting a
    site cascades its domains and memberships;
  - rich text sanitization — script, handlers and `javascript:` are stripped;
  - personal drafts — two users never see or overwrite each other's draft; a
    stale `draft_version` is `409 draft_conflict`;
  - versions/publishing — draft publish, explicit version publish, unchanged
    publish reuse, current published version protected, old published version
    requires confirmation;
  - preview — a valid token renders a draft or version with no-store and
    noindex, while an expired, tampered or foreign-site token is `404`;
  - props struct ↔ JSON Schema stay in sync;
  - every component renders a golden snapshot.
- Tests live next to the code, package name with `_test`.
- Do not write tests that need a local database without a container.

## Naming (Go)

- Packages: short, lowercase, one word, no `_`, no camelCase.
- Files: snake_case. Inside a feature the package already names the domain, so
  no prefix: `handler.go`, `service.go`, `repository.go`, `model.go`.
- Tests: `*_test.go`.
- Exported — PascalCase, unexported — camelCase.
- Interfaces: no `I` prefix, named by behavior (`Renderer`, `TokenIssuer`).
- Abbreviations uppercase: `ID`, `URL`, `HTTP`, `API`, `SEO`.
- Error values: `ErrNotFound`.
- SQL: tables plural snake_case (`pages`, `page_drafts`, `page_versions`),
  columns snake_case (`created_at`).
- goose migrations: `NNNN_description.sql` (`0002_create_pages.sql`).
- API JSON fields: snake_case.
- templ components: one directory per type, lowercase; the props struct is
  `Props`.

## Skills

- Go style, design, errors: `golang-code-style`, `golang-design-patterns`,
  `golang-error-handling`.
- Go tests: `golang-testing`.
- Database: `postgresql-table-design`, `postgresql-code-review`,
  `postgresql-optimization`.

## Before committing

- `gofmt -w .`, `golangci-lint run`, `go test ./...` pass.
- `sqlc generate`, `templ generate` and `go generate ./...` produce no diff.
- Migrations are new files with a working `down`.
