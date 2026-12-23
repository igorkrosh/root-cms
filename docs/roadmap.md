# Roadmap

Milestones for the core module, released as `backend/vX.Y.Z` tags
([ADR 0018](adr/0018-go-module-release-tags.md)). A version is a milestone, not
a date: the tag and the runtime image share the version, `main` stays
source-only, and a release is cut with
`infrastructure/scripts/release-module.sh <version>`.

Before 1.0 breaking changes are allowed; every milestone names what breaks.
Update a milestone's status and scope in the same commit that ships it.

## 0.1 — panel and content core

Shipped. Admin sign-in, roles, permissions and users; sites, domains and
on-demand TLS; pages with mutable versions, explicit publishing, hiding and
rollback; page types with versioned layouts and typed variables (`text`,
`number`, `image`, `file`, `array`); site-wide global variables; files;
site themes and layouts; the Go extension package, embedded panel assets and
module release tags.

Breaking: the schema is a new baseline and does not migrate a volume created
by the pre-migration stack; recreate the volume.

## 0.2 — site themes

Shipped. Sites store a theme name; the built-in `default` theme and extension
themes under `EXTENSIONS_DIR/themes/<name>/` provide layouts and assets; layouts
are listed per site and page types validate against the site's theme. The panel
selects a site's theme. Upgraded `go.laravel.com` to `v0.5.0` and added OCI
labels to the backend image.

Breaking: `GET /api/v1/layouts` is replaced by
`GET /api/v1/sites/{site}/layouts` and extension layouts move to
`EXTENSIONS_DIR/themes/<name>/`.

## 0.3 — content you can compose and preview

Parity with the pre-migration content model, ported to page types and themes.

- Blocks and components in the theme (`hero`, `rich_text`), with a block
  editor in the panel. An ADR comes first: the pre-migration components were
  `templ` packages, and themes are now Laravel views.
- Rich text sanitized on write and again before rendering; raw output only
  where the sanitizer ran (invariant 6).
- Preview links (implemented): `/_preview/<token>` on the site host, the
  `preview.ttl` setting (15m default) and `PREVIEW_SECRET` in env, `no-store`,
  `noindex` and `no-referrer` ([ADR 0008](adr/0008-draft-preview.md)).
- Media in blocks is covered by the existing `image` and `file` variables and
  the shared files store; add nothing new unless blocks need it.

Done when a page is assembled from typed blocks and an unpublished version can
be opened on the site host through a signed link.

## 0.4 — the agent as a client

- API tokens and scopes, and the Tokens screen.
- `Idempotency-Key` on mutating POSTs and attribution on every mutation:
  actor, kind (`human` | `agent` | `mcp`) and token (invariant 5).
- MCP adapter over the same REST API, `docs/agents.md` and the agent API ADR.

Done when an agent with a token can do everything the panel can, with
idempotency and an audit trail.

## 0.5 — the public site

- Locales, sitemap, robots and feeds.
- Rendered-page cache in Redis, keyed by the published version id and its
  `revision`; publishing and editing switch keys without a purge, previews
  never enter the cache.

Done when a published page is served from the cache and invalidated by a
publish or an edit.

## 1.0 — stable contracts

Not a feature milestone. The public surface is frozen and the invariants are
enforced by tests:

- `cms.Run` and `cms.Options`, `api/openapi.yaml`, the theme directory
  contract (`layouts/`, `public/`, `base.html`) and the extension contract.
- The migration baseline is stable; a database upgrades from any 0.x release
  through forward-only migrations without losing data.
- Each of the eight invariants in the root `AGENTS.md` has a test that fails
  when it is broken.

## Out of scope

- Migrating a volume created by the pre-migration stack; recreate it.
- The `templ` renderer; themes are Laravel views.
- Personal drafts; versions are shared.
