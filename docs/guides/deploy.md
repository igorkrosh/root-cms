# Deploy and update

Deployments run the core image with Postgres, Redis and Caddy from
`docker-compose.yml`. The backend binary embeds the admin panel and migrations;
only `storage/` and the client `extensions/` directory live beside it.

## Release a module version

From the repository root on a clean `main`, with the version's section in
`CHANGELOG.md` and its roadmap milestone updated:

```bash
infrastructure/scripts/release-module.sh 1.4.0
git push origin backend/v1.4.0
gh release create backend/v1.4.0 \
  --title "Root CMS backend v1.4.0" \
  --notes-file <(awk '/^## 1\.4\.0/{f=1;next} /^## /{f=0} f' CHANGELOG.md)
```

This creates a release commit with the embedded admin assets and tags it
`backend/v1.4.0`; the image for the same release is tagged `v1.4.0`.

Publish the matching multi-arch image to GHCR from a checkout of the tag:

```bash
docker buildx build --platform linux/amd64,linux/arm64 \
  --build-arg VERSION=v1.4.0 \
  --build-arg REVISION="$(git rev-parse --short backend/v1.4.0)" \
  -t ghcr.io/igorkrosh/root-cms:v1.4.0 \
  -t ghcr.io/igorkrosh/root-cms:latest \
  --push backend
```

The OCI labels in `backend/Dockerfile` link the package to the repository
through `org.opencontainers.image.source`; make a new package public once in
its GitHub package settings.

## Update

Run from the repository root on the target host:

```bash
# 1. Back up the database first.
infrastructure/db/scripts/backup.sh

# 2. Pull the new release tag / image and rebuild the client image if it has
#    Go extensions. The compose `backend` image tag is pinned in the client repo.

# 3. Apply migrations as the schema owner (never the runtime app role).
set -a; . ./.env; set +a
docker compose run --rm \
  -e DATABASE_URL="postgres://$DATABASE_USER:$DATABASE_PASSWORD@db:5432/$DATABASE_NAME?sslmode=disable" \
  backend ./app migrate --force

# 4. Restart and verify.
docker compose up -d backend
curl -fsS https://admin.<APP_DOMAIN>/api/healthz
```

Migrations are forward-only. Keep them expand/contract so the previous binary
keeps working during the restart; roll back the image tag only while the schema
remains compatible with it. The client `extensions/` directory and database
content (pages, versions, page types, variables, files) survive the update.

`EXTENSIONS_DIR` mounts the client themes and assets; it is not part of the
core image. See [extending.md](extending.md) for the client repository layout.
