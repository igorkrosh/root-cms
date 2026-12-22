# 0017 — Go extension package and embedded admin assets

- Status: accepted
- Date: 2026-12-21
- Superseded in part by: [0019](0019-site-themes.md) (client layouts moved
  into themes)

## Context

Clients self-host their sites from their own repositories and may need custom
layouts, styles and Go logic. Editing the core source tree makes every update
overwrite those edits or require manual merges. The Inertia admin panel is a
Vite build in `public/build`; a client binary built from the core module would
otherwise miss or mismatch the panel assets.

## Decision

- `backend/` is an importable Go module at
  `github.com/igorkrosh/root-cms/backend`. Releases are tagged
  `backend/vX.Y.Z`; clients depend on the module by version instead of copying
  the core into their repository.
- The public entry point is `backend/cms`: `cms.Run(extensions...)` and
  `cms.Options(extensions...)`. An extension is a compile-time
  `go.laravel.com` package implementing `Register(*laravel.Registrar) error`;
  it registers routes, views, assets, jobs, listeners, commands, migrations or
  services and is compiled into the client binary. Internal packages are not a
  stable contract.
- Client layouts and public assets live in `EXTENSIONS_DIR` (default
  `extensions`, mounted at `/app/extensions` in compose), outside the core
  binary. Views are registered in the `extensions` namespace; an extension
  layout shadows a built-in layout of the same name. Core updates never replace
  this directory.
- The Vite build is embedded into the core binary: `public/embed.go` embeds
  `public/build` and `favicon.ico`; `support/frontend` mounts the build at
  `/vendor/root-cms/` and renders the Vite tags from the embedded manifest.
  Development mode still uses `public/hot` and the framework's hot helper.
- Release tags must contain the built `public/build` files, because Go modules
  fetch source from the tag. The usual build is `npm run build` before
  `go build`; `public/build/.placeholder` keeps a fresh checkout compilable for
  development without a build.
- Updates bump the core module version and the runtime image tag, run
  migrations as the schema owner and rebuild the client binary; forward-only
  migrations stay expand/contract so the previous binary remains compatible
  during a restart.

## Consequences

- A client repository holds only `go.mod`, `main.go`, its extensions, deployment
  configuration and the pinned core version; the core is never merged into it.
- The extension API is the framework's package registrar for now; narrower
  Root CMS hooks can be added inside `cms` without changing the module boundary.
- Go code cannot be loaded at runtime: adding or changing Go logic rebuilds the
  client binary. Template and CSS changes need no Go rebuild when mounted from
  `EXTENSIONS_DIR`.
- Committing `public/build` into release tags is an explicit exception to the
  rule against committing build artifacts; ordinary development branches keep
  it ignored.

## Alternatives

- Bitrix-style source overlay — rejected for client repositories: it requires
  copying the core tree and a custom sync step, while Go modules pin a version
  without copying or merging.
- Runtime Go plugins or WASM — rejected now: Go has no stable plugin ABI and a
  sandboxed plugin platform is premature.
- Shipping only a base image with a client Dockerfile swapping the binary —
  rejected as the primary model: the binary and `public/` could drift between
  versions; embedding keeps one artifact.
