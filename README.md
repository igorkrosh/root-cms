# Root CMS

Root CMS is a multi-site CMS for building and running websites — designed to be
driven by agents as much as by people.

## How it works

- **Content is data.** A page is an ordered list of typed blocks; props are
  validated against JSON Schema derived from Go structs. An agent composes a
  site through the API without writing code.
- **Components are code.** Markup lives in `backend/theme/` as Go + `templ` and
  ships through the build. Nothing stored in the database is compiled or
  interpreted, so content can never become an execution path.
- **The API is the product.** Every capability of the admin panel exists in the
  REST API. Agents get site-scoped tokens, idempotent writes, an audit trail and
  an MCP adapter; the admin is just another client.

## Repository layout

- `backend/` — Go API (`cmd/api`): health, admin auth, sites, domains, pages,
  mutable versions, page templates, publishing, the public renderer and the
  on-demand TLS check; `cmd/worker` runs the River jobs.
- `frontend/` — admin panel on React/Next.js + HeroUI (login, session gate,
  sites, site settings, pages, the block editor and page templates).
- `infrastructure/` — Caddy, Postgres, Redis, helper scripts.
- `docs/` — architecture, content model, local setup, ADRs (agent guide
  planned).
- `api/openapi.yaml` — the REST contract.
- `docker-compose.yml` — the environment: Caddy, Postgres, Redis, the backend,
  the worker and the admin panel.

## Status

The infrastructure skeleton runs: `docker compose up -d` starts Caddy, Postgres,
Redis, the backend and the admin panel. Caddy routes `admin.<APP_DOMAIN>` to the
admin panel and every other host to the backend, with TLS from its internal CA
in dev and ACME in prod. Postgres keeps data in a volume and separates the
schema owner from the backend's role, so tenant isolation is enforceable from the
first migration; RLS is on the site-scoped tables. Redis is a bounded,
non-persistent cache. The API answers health and the on-demand TLS check,
authenticates the admin panel, creates sites with their primary and extra
domains, deletes them and resolves public hosts to them. Pages are edited as
typed blocks in the admin: versions are mutable and shared, saving is explicit,
publishing moves a pointer, rollback is instant, and the backend renders the
published version at the page path. Versions can be previewed through
short-lived signed links without publishing. Page templates fix the block
structure of a page; pages fill the content, pin an immutable template version
and a River job in the worker rolls a new version out to every bound page while
keeping content for removed slots. Media, locales and the agent API are next. The
design is recorded as decisions in the `AGENTS.md` files and `docs/adr/`, which
the implementation must follow.

## Documentation

- [Project rules](AGENTS.md) — workflow, invariants, commits.
- [Backend](backend/AGENTS.md), [frontend](frontend/AGENTS.md),
  [infrastructure](infrastructure/AGENTS.md), [documentation](docs/AGENTS.md).
- [Architecture](docs/architecture.md) — containers, request flow, TLS.
- [Content model](docs/content-model.md) — pages, blocks, versions, page
  templates, publishing.
- [Local setup](docs/guides/local-dev.md) — env, CA, dev hosts.
- [Architecture decisions](docs/adr/) — why the design is what it is.
- Planned: `docs/agents.md`, `docs/guides/deploy.md`.

## Design rules

The non-negotiables live in [AGENTS.md](AGENTS.md#invariants): API parity,
content is never code, tenant isolation with fail-closed RLS, explicit
publishing with versions, and attribution of every mutation.

## License

Apache License 2.0 — see [LICENSE](LICENSE) and [NOTICE](NOTICE).
Copyright 2026 Igor Kroshkin.

The license does not grant permission to use the Root CMS name or logo: a fork
is welcome to the code, but must ship under its own branding.
