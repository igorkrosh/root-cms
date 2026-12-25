# Root CMS

Root CMS is a multi-site CMS for building and running websites — designed to be
driven by agents as much as by people.

The application is one Laravel Go binary in `backend/`: the REST API, the Inertia
admin panel, the public renderer and an inline queue.

## How it works

- **Content is data.** A page is a path with mutable, shared versions. A page
  type is site-scoped data: a name, a versioned code layout and the text
  variables its versions fill. Nothing stored in the database is compiled or
  interpreted, so content can never become an execution path.
- **Themes and layouts are code.** A theme is a directory of Laravel views and
  static assets under `backend/theme/<name>/` or
  `EXTENSIONS_DIR/themes/<name>/`, rendered by the backend. A site
  stores only its theme name and a page type stores a layout name within that
  theme; nothing in the database is compiled or interpreted.
- **The API is the product.** Every capability of the admin panel exists in the
  REST API. The Inertia panel is one more client; agent tokens and the MCP
  adapter are planned.

## What works today

- **Admin panel:** sign-in, dashboard, users and their roles, sites with their
  domains and theme, workspace settings, site-wide global variables, and pages
  with mutable versions — edit, fork, preview, publish, hide and delete. A page
  pins a site-scoped page type and may pin one of its versions.
- **Settings:** workspace-wide named key/value settings grouped by category,
  managed at `/settings` with search, category filter and pagination
  (`settings:manage`). The seeded `preview.ttl` setting overrides the preview
  lifetime; code falls back to `15m` when it is missing or invalid.
- **Preview links:** a saved version opens on its site host through a signed
  `/_preview/<token>` link, regardless of the page status. The link is signed
  with `PREVIEW_SECRET`, expires after `preview.ttl` (`15m` by default) and
  answers with `no-store`, `noindex` and `no-referrer`; the public path keeps
  rendering only the rolled-out version.
- **Themes:** the built-in `default` theme and themes under
  `EXTENSIONS_DIR/themes/`. Each site selects its theme in site settings; a
  missing layout falls back to `base`, and an unavailable theme to `default`.
- **Page types:** versions with an optional name and comment, a registered
  layout, and typed variables (`text`, `textarea`, `number`, `image`, `file`, `array`) with
  defaults, grouping and type-specific settings; explicit roll-out to every
  page that follows the active version, a forced roll-out that clears per-page
  pins, and guarded deletion.
- **Files:** uploads up to 8 MiB on the public disk (SVGs pass a drawing-only
  allowlist) and renaming, used by image, file and array variables.
- **Public rendering:** a published page on a site host renders the effective
  type version's layout within the site's theme (or `base`) with the title,
  SEO, resolved page variables and site-wide globals; array items and nested
  files are expanded.
- **API:** `/api/auth/*` and `/api/v1/*` over cookie sessions backed by
  Postgres, with database-driven permissions; [`api/openapi.yaml`](api/openapi.yaml)
  is the contract.
- **Infrastructure:** Caddy terminates TLS and routes by host, Postgres is the
  source of truth with fail-closed RLS, Redis holds the cache and rate limits.
  The queue is inline.

Not ported yet: blocks and rich text, a media library, agent tokens and the MCP
adapter.

## Repository layout

- `backend/` — importable Go module (`github.com/igorkrosh/root-cms/backend`)
  with `cms.Run` as the public entry point, the embedded Inertia admin panel,
  the API, public renderer and queue (inline today); client themes and Go
  extensions live outside the core. Rules in [backend/AGENTS.md](backend/AGENTS.md).
- `infrastructure/` — Caddy, Postgres, Redis and helper scripts.
- `docs/` — architecture, content model, local setup and ADRs.
- `api/openapi.yaml` — the REST contract and the single source of truth for the
  API.
- `docker-compose.yml` — the full environment; `docker-compose.dev.yml` adds
  hot reload for the Go and Vite development servers.

## Quick start

Requires Docker Engine with the Compose plugin. The full guide, including the
local CA and dev hosts, is in [docs/guides/local-dev.md](docs/guides/local-dev.md).

```bash
cp .env.example .env
# Fill in the required values; the environment refuses to start without them:
#   APP_KEY (base64: + openssl rand -base64 32), INTERNAL_API_SECRET,
#   PREVIEW_SECRET, DATABASE_PASSWORD, DATABASE_APP_PASSWORD, ADMIN_EMAIL,
#   ADMIN_PASSWORD
# Generate secrets with: openssl rand -hex 32
# .env enables the dev overlay (COMPOSE_FILE), so this starts Go and Vite in
# hot-reload mode; see the local setup guide for the release image.
docker compose up -d

# Migrations run as the schema owner; the first admin is created as the app role.
# In the dev overlay the source mount hides the image's ./app binary, so use
# `go run .`; a release image runs `./app` instead.
set -a; . ./.env; set +a
docker compose run --rm \
  -e DATABASE_URL="postgres://$DATABASE_USER:$DATABASE_PASSWORD@db:5432/$DATABASE_NAME?sslmode=disable" \
  backend go run . migrate --force
docker compose run --rm backend go run . admin:bootstrap
```

The admin panel is `https://admin.<APP_DOMAIN>`; a site host renders its
published pages.

## Documentation

- [Project rules](AGENTS.md) — workflow, invariants and commits.
- [Backend](backend/AGENTS.md), [infrastructure](infrastructure/AGENTS.md) and
  [documentation](docs/AGENTS.md).
- [Architecture](docs/architecture.md) — containers, request flow and TLS.
- [Content model](docs/content-model.md) — pages, versions, publishing and page
  types.
- [Roadmap](docs/roadmap.md) — release milestones and the 1.0 bar.
- [Changelog](CHANGELOG.md) — release history.
- [Local setup](docs/guides/local-dev.md) — env, CA and dev hosts.
- [Architecture decisions](docs/adr/) — why the design is what it is.
- [Extending](docs/guides/extending.md) — client repositories and extensions.
- [Deploy](docs/guides/deploy.md) — updating a deployment.
- Planned: the agent guide (`docs/agents.md`).

## Design rules

The non-negotiables live in [AGENTS.md](AGENTS.md#invariants): API parity,
content is never code, tenant isolation with fail-closed RLS, explicit
publishing with versions, and attribution of every mutation.

## License

Apache License 2.0 — see [LICENSE](LICENSE) and [NOTICE](NOTICE).
Copyright 2026 Igor Kroshkin.

The license does not grant permission to use the Root CMS name or logo: a fork
is welcome to the code, but must ship under its own branding.
