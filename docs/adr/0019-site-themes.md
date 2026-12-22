# 0019 — Site themes and theme-scoped layouts

- Status: accepted
- Date: 2026-12-22
- Superseded in part: [0015](0015-page-types.md) (global layouts),
  [0017](0017-go-extension-package.md) (extension layouts)

## Context

Layouts were a global list of views under `resources/views/layouts/` plus
`EXTENSIONS_DIR/views/layouts/`, so every site rendered through the same set of
templates. Sites need distinct presentation while sharing the same page types,
variables and editing flow, and clients need to add themes without editing the
core tree.

## Decision

- A theme is code: a directory with `layouts/*.html` and `public/*` assets.
  The built-in `default` theme is embedded from `backend/theme/default/`; a
  client theme lives under `EXTENSIONS_DIR/themes/<name>/` and replaces a
  built-in theme of the same name. Every theme provides `layouts/base.html`.
- A site stores only `sites.theme` (default `default`). The name is chosen in
  site settings and exposed by the site API; unknown names are rejected on
  write.
- A page type stores a layout name within the site's theme, not a theme-
  qualified view. Layouts are listed and validated per site through
  `GET /api/v1/sites/{siteID}/layouts`. Switching a theme leaves page types and
  versions unchanged.
- The renderer resolves the site's theme and its layout: a missing layout uses
  the theme's `base`, and an unavailable theme uses the built-in `default`.
  Theme assets are served at `/vendor/themes/<name>/` with content hashes.
- Theme templates use Laravel views under a per-theme namespace; assets and
  layouts are discovered once at startup.

## Consequences

- One site can change its entire presentation without touching content, and a
  deployed theme can be removed without breaking published pages.
- Existing page types may name a layout the new theme does not provide; the
  renderer falls back to `base` and the editor offers the new theme's layouts.
- A new theme is a code change and a deploy, not a database operation.

## Alternatives

- A global layout list with per-theme overrides — rejected: switching themes
  would change the meaning of a stored layout without a site setting.
- Theme names stored as a foreign key to a database table — rejected: themes
  are code; a database row cannot make new templates executable.
