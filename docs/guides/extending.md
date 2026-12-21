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
    ├── views/layouts/*.html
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
    ├── views/layouts/*.html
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

- `views/layouts/*.html` are discovered as page layouts in the `extensions`
  namespace. A file with the same name as a built-in layout shadows it; a new
  name is added to `GET /api/v1/layouts` and the page type editor.
- `public/*` is served at `/vendor/extensions/*` and is available on site hosts.
- Files in the directory are client-owned: updating the core image or module
  does not touch them.

Only layouts, partials and static assets belong here today. Go code is compiled
from the client's Go module, not loaded from this directory.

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
```

The script builds in a temporary worktree with `npm ci && npm run build` and
creates a local annotated tag; pushing it publishes the module. Clients then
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
