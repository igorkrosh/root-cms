# Changelog

Releases are tagged `backend/vX.Y.Z`; the runtime image shares the version.

## 0.2.0 — 2026-12-22

### Added

- Site themes: a site stores a theme name; the built-in `default` theme and
  extension themes under `EXTENSIONS_DIR/themes/<name>/` provide layouts and
  assets. Layouts are listed per site, page types validate against the site's
  theme, and rendering falls back to `base` and `default`.
- Theme selection in the site settings panel.
- OCI labels on the backend image.
- Release roadmap.

### Changed

- Upgraded `go.laravel.com` from `v0.4.0` to `v0.5.0`.
- Removed stale experiment-branch notes from documentation and `AGENTS.md`.

### Breaking

- `GET /api/v1/layouts` is replaced by `GET /api/v1/sites/{site}/layouts`.
- Extension layouts move to `EXTENSIONS_DIR/themes/<name>/`.

## 0.1.0 — 2026-12-21

Initial Laravel Go release.

### Added

- Admin sign-in, roles, permissions and user management.
- Sites, domains and on-demand TLS.
- Pages with mutable versions, explicit publishing, hiding and rollback.
- Page types with versioned layouts and typed variables (`text`, `number`,
  `image`, `file`, `array`).
- Site-wide global variables and files.
- Public rendering of published versions within the site theme.
- Importable Go module with the `cms.Run` entry point and extension package.
- Embedded Inertia admin panel assets and module release tags.

### Breaking

- The schema is a new baseline and does not migrate a volume created by the
  pre-migration stack; recreate the volume.
