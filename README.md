# Root CMS

> **Experiment branch.** `backend/` is being rewritten as a Laravel Go
> application: the API, the Inertia admin panel and the public renderer in one
> binary. It currently serves the admin panel (login, dashboard, sites, pages and
> versions) and the API. `main` is intact and is the fallback if the migration
> fails. The component library (`backend/theme/`) and the migrations
> (`backend/db/migrations/`) are kept for the port.

Root CMS is a multi-site CMS for building and running websites — designed to be
driven by agents as much as by people.

## How it works

- **Content is data.** A page is a path with versions; its variables are data.
  An agent composes a site through the API without writing code.
- **Templates are code.** Page templates and block markup live in the project
  and ship through the build; the admin passes them variables. Nothing stored in
  the database is compiled or interpreted, so content can never become an
  execution path.
- **The API is the product.** Every capability of the admin panel exists in the
  REST API. Agents get site-scoped tokens, idempotent writes, an audit trail and
  an MCP adapter; the admin is just another client.

## Repository layout

- `backend/` — being rewritten as a Laravel Go application: the API, the admin
  panel (Inertia), the public renderer and the queue worker. `theme/` keeps the
  previous component library for reference, `db/migrations/` the schema to port.
- `infrastructure/` — Caddy, Postgres, Redis, helper scripts.
- `docs/` — architecture, content model, local setup, ADRs (agent guide
  planned).
- `api/openapi.yaml` — the REST contract.
- `docker-compose.yml` — the environment: Caddy, Postgres, Redis and the
  Laravel Go backend.

## Status

Experiment branch: `backend/` is a Laravel Go application that serves the admin
panel (`/login`, dashboard, sites and pages) and the API; page content variables,
the new template system and the public renderer are being designed and ported
next. `main` holds the working system described by the rest of this file: pages,
mutable versions, explicit publishing, preview links, page templates with
roll-out, and the Next.js admin panel. The migration is recorded in `docs/adr/`
as it lands.

## Documentation

- [Project rules](AGENTS.md) — workflow, invariants, commits.
- [Backend](backend/AGENTS.md),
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
