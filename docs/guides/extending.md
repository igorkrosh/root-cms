# Extending Root CMS

Root CMS is imported as a Go module. A client repository owns its templates,
assets, Go extensions and deployment configuration; the core lives in the
module version pinned by that repository. Updates change the pinned version and
never overwrite the client's files.

## Client repository

Without Go logic, the repository needs only deployment files and an extensions
directory:

```
client-site/
├── docker-compose.yml       # image: root-cms:v1.4.0
├── .env.example
└── extensions/
    ├── themes/
    │   └── corporate/
    │       ├── layouts/*.html
    │       └── public/*
    └── public/*
```

With Go logic, add a Go module and a binary entrypoint:

```
client-site/
├── go.mod                   # require github.com/igorkrosh/root-cms/backend v1.4.0
├── go.sum
├── main.go
└── extensions/
    ├── extension.go
    ├── themes/
    │   └── corporate/
    │       ├── layouts/*.html
    │       └── public/*
    └── public/*
```

```go
package main

import (
    "example.com/client/extension"

    "github.com/igorkrosh/root-cms/backend/cms"
)

func main() {
    cms.Run(extension.Extension{})
}
```

An extension implements `go.laravel.com`'s package contract:

```go
func (Extension) Register(app *laravel.Registrar) error {
    app.Web(func(route *routing.Router, cfg *config.Config) {
        route.Get("/client/ping", handler)
    })
    return nil
}
```

The official core binary uses the same public package: `main.go` calls
`cms.Run()`.

## Extensions directory

`EXTENSIONS_DIR` defaults to `extensions`, resolved against `APP_BASE_PATH`
(`/app` in the container). Compose mounts `./backend/extensions` at
`/app/extensions:ro`.

- `themes/<name>/layouts/*.html` are the page layouts of a theme. A theme
  needs `layouts/base.html`; a theme with the same name as a built-in one
  replaces it. Installed themes appear in `GET /api/v1/themes` and in a site's
  settings, and a site's layouts appear in `GET /api/v1/sites/{siteID}/layouts`
  and the page type editor. A layout whose name is missing in the active theme
  falls back to its `base`.
- `themes/<name>/public/*` is served at `/vendor/themes/<name>/*` on site
  hosts. Layouts reference it with `{{vendorAsset "themes" "corporate/theme.css"}}`.
- `public/*` outside a theme is served at `/vendor/extensions/*` on site hosts.
- A file whose name starts with `_` under `layouts/` is a partial, not a
  selectable layout; `{{/* title: … */}}` sets its panel title.
- Files in the directory are client-owned: updating the core image or module
  does not touch them.

Only theme templates, partials and static assets belong here today. Go code is
compiled from the client's Go module, not loaded from this directory.

## Admin assets

The Inertia/Vite build is embedded in the core binary and served at
`/vendor/root-cms/*`. `npm run build` must run before `go build`; the Dockerfile
does this in its assets stage.

Go module releases are tagged `backend/vX.Y.Z` on a detached child commit with
the built `backend/public/build`; `main` keeps that directory ignored. From the
repository root, on a clean tree with the release version chosen:

```bash
infrastructure/scripts/release-module.sh 1.4.0
git push origin backend/v1.4.0
gh release create backend/v1.4.0 \
  --title "Root CMS backend v1.4.0" \
  --notes-file <(awk '/^## 1\.4\.0/{f=1;next} /^## /{f=0} f' CHANGELOG.md)
```

The script builds in a temporary worktree with `npm ci && npm run build` and
creates a local annotated tag; pushing it publishes the module, and the GitHub
release records the version's `CHANGELOG.md` notes. Clients then
pin `github.com/igorkrosh/root-cms/backend v1.4.0` and need no Node build for
the core panel. See [ADR 0018](../adr/0018-go-module-release-tags.md).

## Updating

1. Back up the database.
2. Bump the core module version in `go.mod` and the runtime image tag.
3. Rebuild the client binary/image. A broken extension API fails the build.
4. Run migrations as the schema owner: `./app migrate --force`.
5. Restart the container and check `/up` and a public page.

If the core API broke, fix the extension and rebuild; the client's files are
not replaced by the update.
