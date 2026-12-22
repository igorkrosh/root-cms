# AGENTS.md — Root CMS

> **Experiment branch `experiment/laravel-go-backend-migration`.** The backend
> and the admin panel were removed to migrate both to a Laravel Go application in
> `backend/` (Inertia pages instead of a separate admin frontend). `main` is
> intact and is the fallback if the migration fails. Until the scaffold lands the
> file below describes the target state; each migration commit updates it.

## What it is

Root CMS is a multi-site CMS for building and running websites. Its defining
property is that it is **agentic-first**: an AI agent is a first-class client,
not a human driving a browser.

- Content is edited through the API. Pages are built from typed blocks, so an
  agent composes a site without writing code.
- Themes and layouts are code: Laravel views and assets under
  `backend/theme/<name>/` or `EXTENSIONS_DIR/themes/<name>/`, shipped through
  the build. Each site selects a theme. Nothing from the database is compiled
  or interpreted.
- The admin panel is one more API client. Everything it can do, the API can do.

Monorepo: backend, admin frontend, infrastructure, documentation.

## Status

Status: this is the Laravel Go migration branch. The previous backend and the
admin panel are removed. `backend/` now holds a Laravel Go application that
serves the Inertia admin panel (sign-in, dashboard, users and their roles, sites
with their domains and themes, pages and versions with explicit publishing,
versioned page types and their typed variables, and live site-wide global
variables) and the
API under `/api/auth/*` and `/api/v1/*` with database-driven permissions.
`caddy`, `db`, `redis` and `backend` run; sessions live in Postgres and the
cache in Redis, while the queue is inline. A page type names a registered Laravel
view layout and the text fields its versions fill; a page follows the active type
version or pins one, and the public renderer renders the effective layout
within the site's theme with the title, SEO, page variables and site-wide
globals on site hosts, while blocks, preview links and media are not ported yet. `main`
remains the working system and the fallback. `backend/` is an importable Go
module (`cms.Run` is the public entry point for client binaries with compile-time
extensions); the Inertia panel is embedded in the binary, while client themes
and assets live in `EXTENSIONS_DIR`. Each container file keeps its own `Status`
section up to date once something runs.

## Invariants

Rules that must never be broken silently. If a task requires breaking one, stop
and ask.

1. **One implementation, two faces.** Every capability of the admin panel exists
   in the API. Since the admin panel is Inertia, one handler serves both: it
   returns props for the browser and JSON for agents. `api/openapi.yaml` covers
   the agent surface. A second endpoint or a second implementation of the same
   action is a bug. See [ADR 0014](docs/adr/0014-laravel-go-backend.md).
2. **Content is data, never code.** Nothing stored in the database is compiled
   or interpreted. Component markup and code layouts live under
   `backend/theme/<name>/` or `EXTENSIONS_DIR/themes/<name>/` and ship through
   the build; a page type is data and only names a code layout and the keys of
   its text variables, and a site stores only its theme name.
3. **Tenant isolation.** Every content query is scoped to a site. Postgres RLS
   is enabled and fails closed when no site is set; a missing site scope is an
   incident, not a bug.
4. **Explicit publishing.** Versions are mutable and shared; a version never
   renders publicly except through a signed preview link or when the page rolls
   it out. A page is `draft`, `published` or `hidden`; publishing, hiding,
   rollback and roll-out all name the version explicitly and are reversible.
5. **Attribution.** Every mutation records actor, kind (`human`|`agent`|`mcp`)
   and token. Mutating POSTs accept `Idempotency-Key`.
6. **Sanitized HTML.** Rich text is sanitized on write against an allowlist
   and again before rendering. `templ.Raw` is allowed only in the rich text
   component and receives sanitized input only.
7. **Forward-only migrations.** Migrations are embedded in the binary and
   applied at startup; an applied migration is never edited.
8. **Configuration.** Secrets come only from env. Redis is a cache, never a
   source of truth.

## Architecture

- One entry point: Caddy terminates TLS and routes by host. `admin.<domain>` →
  the admin panel; every other host → backend (public rendering and API). On
  this branch both go to the same Laravel Go application.
- The backend is one Laravel Go binary: HTTP, the Inertia admin panel, the
  public renderer and the queue worker. The MCP adapter is planned and talks to
  the same REST API.
- Postgres is the source of truth, including jobs. Redis holds sessions, rate
  limits, rendered pages and cache invalidation only; it is never a source of
  truth.
- Public pages are rendered server-side from the version a published page rolls
  out. Other versions are reachable only through signed preview links.
- Custom domains are issued TLS certificates on demand; Caddy asks the backend
  whether a host belongs to a site before issuing.

## Containers

- `backend/` — Laravel Go API, public renderer, Inertia admin panel, queue
  worker. Rules: `backend/AGENTS.md`.
- `frontend/` — removed on this branch: the admin panel moves into `backend/`.
  The Next.js implementation stays on `main`.
- `infrastructure/` — Caddy, Postgres, Redis, scripts.
  Rules: `infrastructure/AGENTS.md`.
- `docs/` — documentation and ADRs. Rules: `docs/AGENTS.md`.
- `api/openapi.yaml` — the REST contract. Source of truth for backend stubs and
  frontend types; generated code lands in both containers.
- `docker-compose.yml` — the whole environment (appears with the first service).

## Commands (target)

`docker compose` is the only entry point; there is no Makefile.

| Task | Command |
|---|---|
| Start the environment (dev, hot reload) | `docker compose up --build` |
| Run the release image locally | `COMPOSE_FILE=docker-compose.yml docker compose up --build backend` |
| Stop | `docker compose down` |
| Rebuild one service | `docker compose up --build backend` |
| Service logs | `docker compose logs -f <service>` |
| Validate compose | `docker compose config` |

Per-container commands (Go, npm, sqlc, templ) live in the container `AGENTS.md`
files.

## Conventions

- Secrets only from env; `.env` is gitignored, `.env.example` is committed.
- Do not commit `node_modules`, build artifacts, binaries, uploads or backups.
- Every content entity carries `site_id`; reads and writes are filtered by the
  current site, including when the caller is an agent.
- Admin and API routes are guarded by middleware: authentication, then site
  membership, then permission.
- Generated code is committed. Generation must be reproducible: a fresh
  `sqlc generate`, `templ generate` or OpenAPI generation produces no diff.
- License: Apache-2.0 (see `LICENSE`, `NOTICE`). New dependencies must be
  compatible with it: MIT, BSD, ISC, Apache-2.0 and MPL-2.0 are fine; GPL, AGPL
  and SSPL are rejected; anything else, or an unclear license, ask first. Do not
  edit `LICENSE` or `NOTICE`, and keep the license files of vendored third-party
  code (`.agents/skills/`) in place.
- Language-specific rules live in the container file. Changing a container's
  behavior means updating its `AGENTS.md` and `docs/`.
- Documentation is English; file names, commands, env keys and OpenAPI keys are
  English.

## Skills

Load the matching skill with the `skill` tool before the work, not after;
skills are installed under `.agents/skills`. If a skill is named explicitly
(`@skill-id`), loading it is mandatory. The container `AGENTS.md` wins over the
generic advice in a skill.

| When you... | Load |
|---|---|
| write or review any Go | `golang-code-style`, `golang-design-patterns`, `golang-error-handling` |
| read Go coming from PHP/Laravel habits | `go-for-laravel-developers` |
| write or change Go tests | `golang-testing` |
| write backend code: handlers, routes, middleware, services | `writing-laravel-go-apps`, `laravel-go-best-practices` |
| touch models, queries, migrations, factories | `database-and-models`, `laravel-go-database` |
| touch login, sessions, guards, policies, permissions | `auth-and-authorization` |
| accept or validate request input | `validation-and-input` |
| add jobs, workflows, events, listeners, schedules | `queues-and-workflows` |
| write or fix backend tests | `testing-laravel-go-apps`, `laravel-go-testing` |
| bump `go.laravel.com` | `upgrading-laravel-go` |
| build Inertia/React pages, forms, shared props | `inertia-frontend`, `laravel-inertia-react` |
| design or reshape UI | `frontend-design`, `heroui-react` |
| optimize React rendering | `vercel-react-best-practices` |
| write TypeScript types | `typescript-expert` |
| change schema, indexes, RLS or a slow query | `postgresql-table-design`, `postgresql-optimization` |
| review Postgres code | `postgresql-code-review` |
| design or review an endpoint or `api/openapi.yaml` | `api-design-patterns` |
| audit the backend | `laravel-go-audit` |
| write a Dockerfile or a compose service | `docker-patterns`, `multi-stage-dockerfile` |
| add meta tags, sitemap or Open Graph to the public site | `seo-best-practices` |

Not used in this repository: `nuxt`, `next-*`, `heroui-native`,
`heroui-migration`, `react` (json-render) — they target other stacks.

## Workflow

Every task goes through three phases.

### 1. Plan (agent `plan`)

- Break down the task, clarify requirements, fix the boundaries and the
  acceptance criteria.
- Do not write code until the plan is agreed.

### 2. Build (agent `build`)

1. **Tests first**, when it makes sense:
   - logic, API, storage, bug fixes → a failing test that describes the
     behavior;
   - docs, configs, renames, reformatting → no tests, say why.
2. **Code** — the minimal implementation that makes the tests pass.
3. **Checks** — see Definition of Done.
4. All green → **documentation**: update `docs/`, `api/openapi.yaml` and the
   affected `AGENTS.md` files in the same commit; describe new endpoints,
   behavior and env vars.
5. Propose a commit (only on confirmation). Do not push.

### Definition of Done

- New or changed code is covered by tests, and the tests pass.
- Formatting, linting and type checks are clean.
- Generated code has no diff (`sqlc generate`, `templ generate`, OpenAPI).
- Documentation, OpenAPI and `AGENTS.md` are updated in the same commit.
- A change touches one container; otherwise, separate commits.

## Documentation

Structure of `docs/`:

- `docs/architecture.md` — containers, request flow, rendering.
- `docs/content-model.md` — pages, blocks, page templates, drafts, versions,
  publishing.
- `docs/agents.md` — agent API: tokens, scopes, idempotency, audit, MCP.
- `docs/roadmap.md` — release milestones and the 1.0 bar.
- `docs/guides/` — local setup, deploy, custom domains.
- `docs/adr/NNNN-*.md` — architecture decision records.
- `api/openapi.yaml` (repository root) — the contract. Documentation links to
  it; there is exactly one source of truth.

Rules:

- Documentation changes in the same commit as the change.
- New endpoint → edit `api/openapi.yaml` first, then generate.
- New env var → `.env.example` + `docs/`.
- Go: doc comments on exported symbols. Frontend: JSDoc on public composables.
- A significant decision (stack, schema, tenancy, agent protocol) → `docs/adr/`.
- Do not duplicate code or OpenAPI — link to it.

## Commits

- Conventional Commits: `<type>(<scope>): <description>`; description in
  English, lowercase, no trailing period.
- Types: `feat`, `fix`, `refactor`, `perf`, `test`, `docs`, `build`, `ci`,
  `chore`.
- Scope is the container: `backend`, `frontend`, `infra`, `docs`, plus `panel`
  on this branch. `panel` covers the Inertia admin panel and its wiring
  (`backend/resources/**`, shared panel props); `backend` stays for the API,
  handlers, schema, actions and background work. `frontend` belongs to the
  Next.js container that exists on `main`, not on this branch.
  Example: `feat(backend): add page versions`.
- `docs` is used only when documentation is the entire change (a rule fix, a
  broken link, a guide with no code) — never as a follow-up commit for a change
  that also touched code. It takes a scope only when the area is concrete
  (`docs(infra)`), otherwise no scope (`docs: ...`); never `docs(docs)`.
  Splitting one change into `feat(...)` + `docs(...)` is a review blocker.
- Documentation that describes a change ships in it: `AGENTS.md` (root or
  container), the affected `docs/` files and a new ADR are part of the code
  commit. A status update in `AGENTS.md` is one commit with the change it
  reports.
- `AGENTS.md` takes the scope of the container whose behavior changed. The root
  `AGENTS.md` has no scope of its own: it travels with the change it describes,
  and a root file plus one container is still a single-container commit.
- Description is a past participle: `added`, `fixed`, `changed`, `updated`,
  `removed`.
- One commit — one logical change; do not mix containers.
- Breaking change: `<type>(<scope>)!: ...` plus a `BREAKING CHANGE:` section.
- Do not add AI authorship trailers (`Co-authored-by`, `Generated-by`, etc.).
- Branches: `<type>/<short-description>`, e.g. `feat/page-versions`.
- `git commit` only on an explicit user request; never commit on your own.
- `git push` is forbidden.

## Before committing

- `docker compose config` passes.
- The checks from the affected container's `AGENTS.md` pass.
- Generated code is up to date and committed.
