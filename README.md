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

- `backend/` — Go API, public renderer, component library, worker (planned).
- `frontend/` — admin panel on React/Next.js (planned).
- `infrastructure/` — Caddy, Postgres, Redis, scripts (planned).
- `docs/` — architecture, content model, agent guide, ADRs (planned).
- `api/openapi.yaml` — the REST contract (planned).
- `docker-compose.yml` — the whole environment (planned).

## Status

Nothing is implemented yet. The design is recorded as decisions in the
`AGENTS.md` files, which the implementation must follow.

## Documentation

- [Project rules](AGENTS.md) — workflow, invariants, commits.
- [Backend](backend/AGENTS.md), [frontend](frontend/AGENTS.md),
  [infrastructure](infrastructure/AGENTS.md), [documentation](docs/AGENTS.md).
- [Architecture decisions](docs/adr/) — why the design is what it is.
- Planned: `docs/architecture.md`, `docs/content-model.md`, `docs/agents.md`,
  `docs/guides/`.

## Design rules

The non-negotiables live in [AGENTS.md](AGENTS.md#invariants): API parity,
content is never code, tenant isolation with fail-closed RLS, explicit
publishing with revisions, and attribution of every mutation.

## License

Apache License 2.0 — see [LICENSE](LICENSE) and [NOTICE](NOTICE).
Copyright 2026 Igor Kroshkin.

The license does not grant permission to use the Root CMS name or logo: a fork
is welcome to the code, but must ship under its own branding.
