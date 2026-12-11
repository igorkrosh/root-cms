# Local development

> **Experiment branch.** `backend/` is a Laravel Go application: it serves the
> admin panel and the session API; sites, pages, page types and a view-based
> public renderer are ported on top of it. The commands and endpoints below
> describe the target
> behaviour and work again once the rest of the port lands; `main` has the
> working setup.

Runs the compose environment on a development machine: `caddy`, `db`, `redis`
and the backend. The panel asks for a login; the first admin comes from `.env`
and is created by `admin:bootstrap`. Sites are created at `/sites`, pages at
`/sites/<id>/pages`; a public host renders its published pages, and a host that
belongs to no site is `404` and gets no certificate.

## Prerequisites

- Docker Engine with the Compose plugin.
- `certutil` (NSS) if you want Chrome or Firefox to trust the local CA:
  Debian/Ubuntu `sudo apt install libnss3-tools`, Fedora
  `sudo dnf install nss-tools`, macOS `brew install nss`.

## Start

From the repository root:

```bash
cp .env.example .env
# fill in the required secrets, the environment does not start without them:
#   INTERNAL_API_SECRET, PREVIEW_SECRET, DATABASE_PASSWORD,
#   DATABASE_APP_PASSWORD, ADMIN_EMAIL, ADMIN_PASSWORD
openssl rand -hex 32
docker compose up -d
# Migrations run as the schema owner; the admin bootstrap runs as the app role.
set -a; . ./.env; set +a
docker compose run --rm \
  -e DATABASE_URL="postgres://$DATABASE_USER:$DATABASE_PASSWORD@db:5432/$DATABASE_NAME?sslmode=disable" \
  backend ./app migrate --force
docker compose run --rm backend ./app admin:bootstrap
docker compose logs -f caddy
```

These values are required by design: `docker compose config` and
`docker compose up` fail while any of them are empty. `ADMIN_EMAIL` and
`ADMIN_PASSWORD` (at least 12 characters) create the first admin through
`admin:bootstrap`, only while no active user with `admin:access` exists;
changing them later has no effect.

## Dev mode (hot reload)

`.env` selects the development overlay through `COMPOSE_FILE`:

```
COMPOSE_FILE=docker-compose.yml:docker-compose.dev.yml
```

The overlay builds the `dev` stage of `backend/Dockerfile` (Go and Node in one
image), binds `./backend` into the container and runs `npm run dev`: air
rebuilds and restarts the Go server and the queue worker, Vite serves the panel
with hot reload. Nothing has to be installed on the host.

The admin panel keeps its usual `https://admin.<APP_DOMAIN>` address: Caddy
terminates TLS and proxies Vite's modules and its HMR socket (`/__vite_hmr`)
from the same origin, so there is no mixed content and no extra host. Only Caddy
publishes ports; Vite stays inside the compose network.

- `.go`, `go.mod` and `go.sum` changes rebuild and restart the server.
- `resources/js` and `resources/css` changes appear without a reload (React Fast
  Refresh).
- `resources/views` are embedded in the binary: restart the backend container
  (`docker compose restart backend`).
- Migrations still run as the schema owner; the dev server runs as
  `DATABASE_APP_USER`.

To run the release image locally instead, drop the overlay for one command:

```bash
COMPOSE_FILE=docker-compose.yml docker compose up -d --build backend
```

The `dev` stage installs Node in the image, so its first build is slower than
the release image.

## Trust the local CA

Dev certificates are issued by Caddy's internal CA. Install its root certificate
on the host (the container must be running):

```bash
infrastructure/caddy/scripts/trust-caddy-ca.sh    # Linux, macOS, WSL
infrastructure/caddy/scripts/trust-caddy-ca.ps1   # Windows, as administrator
```

Without this a browser shows `ERR_CERT_AUTHORITY_INVALID` and `curl` needs
`-k`. The CA lives in the `caddy_data` volume: after `docker compose down -v`
it is new, so run the script again.

## Certificates and the clock

Dev certificates are signed with the host clock. If the clock moves ahead — a
VM resumed from a snapshot, a manual change, a resumed laptop — Caddy can issue
an intermediate or a leaf that is "not yet valid" once NTP corrects the time.
The browser then answers `ERR_CERT_DATE_INVALID`: the admin panel stalls on
`Loading…`, the HMR WebSocket cannot connect, and `curl` needs `-k`. The Caddy
healthcheck validates TLS, so `docker compose ps` shows `unhealthy` instead of
hiding it.

Keep the host on NTP (`timedatectl` on Linux). To inspect and repair the local
chain:

```bash
infrastructure/caddy/scripts/rotate-local-ca.sh check    # exit 1 on an expired or future-dated certificate
infrastructure/caddy/scripts/rotate-local-ca.sh rotate   # reissue the intermediate and every leaf
```

`rotate` keeps the root, so the host trust store is unchanged and
`trust-caddy-ca.sh` does not have to run again. The intermediate is valid for 90
days; leaves keep Caddy's short lifetime. Hard-reload the browser afterwards.

## Hosts

`<APP_DOMAIN>` and `admin.<APP_DOMAIN>` resolve to loopback in modern browsers.
For `curl`, Go and other tools the hosts file has to say so explicitly:

```bash
infrastructure/scripts/map-local-domain.sh                    # + admin.<APP_DOMAIN>
infrastructure/scripts/map-local-domain.ps1                   # Windows
infrastructure/scripts/map-local-domain.sh site-a.localhost   # extra site hosts
```

The default dev domain is `root-cms.localhost`.

## Check

```bash
curl https://admin.root-cms.localhost/healthz          # {"status":"ok"} — Caddy itself
curl https://admin.root-cms.localhost/api/healthz      # {"status":"ok"} — the backend
curl https://admin.root-cms.localhost/                 # 307 → /login without a session
curl https://admin.root-cms.localhost/login            # login page
curl -c /tmp/cms.txt -H 'Content-Type: application/json' \
  -d '{"email":"<ADMIN_EMAIL>","password":"<ADMIN_PASSWORD>"}' \
  https://admin.root-cms.localhost/api/auth/login      # 200 + cms_session cookie
curl -b /tmp/cms.txt https://admin.root-cms.localhost/api/auth/me  # user + permissions
# Create a site; its host is what the public page resolves to.
curl -b /tmp/cms.txt -H 'Content-Type: application/json' \
  -d '{"name":"Site A","host":"site-a.localhost"}' \
  https://admin.root-cms.localhost/api/v1/sites       # 201
curl -b /tmp/cms.txt https://admin.root-cms.localhost/api/v1/sites # the list
# Domain management: add, list, remove (the oldest domain stays primary).
curl -b /tmp/cms.txt -H 'Content-Type: application/json' \
  -d '{"host":"blog.site-a.localhost"}' \
  https://admin.root-cms.localhost/api/v1/sites/$SITE_ID/domains   # 201
curl -b /tmp/cms.txt https://admin.root-cms.localhost/api/v1/sites/$SITE_ID/domains
curl -b /tmp/cms.txt -X DELETE \
  https://admin.root-cms.localhost/api/v1/sites/$SITE_ID/domains/blog.site-a.localhost  # 204
# Pages: the block types and their JSON Schemas, then create, edit and publish.
# The admin editor uses the same component list to build its forms.
# PAGE_ID comes from the create response; VERSION_ID from the versions list.
curl -b /tmp/cms.txt https://admin.root-cms.localhost/api/v1/components
curl -b /tmp/cms.txt -H 'Content-Type: application/json' \
  -d '{"path":"/about","title":"About us"}' \
  https://admin.root-cms.localhost/api/v1/sites/$SITE_ID/pages        # 201
curl -b /tmp/cms.txt https://admin.root-cms.localhost/api/v1/sites/$SITE_ID/pages/$PAGE_ID/versions
# Save the version in place; revision is the value the client read.
curl -b /tmp/cms.txt -X PUT -H 'Content-Type: application/json' \
  -d '{"title":"About us","seo":{"title":"About","description":"What we do"},"blocks":[{"type":"hero","props":{"heading":"About us"}},{"type":"rich_text","props":{"html":"<p>Hello</p>"}}],"revision":1}' \
  https://admin.root-cms.localhost/api/v1/sites/$SITE_ID/pages/$PAGE_ID/versions/$VERSION_ID  # 200
# Fork the version; the source stays untouched.
curl -b /tmp/cms.txt -H 'Content-Type: application/json' -d '{"from_version_id":"'$VERSION_ID'","name":"Before launch"}' \
  https://admin.root-cms.localhost/api/v1/sites/$SITE_ID/pages/$PAGE_ID/versions  # 201
# Roll out an explicit version; the public page follows it.
curl -b /tmp/cms.txt -H 'Content-Type: application/json' -d '{"version_id":"'$VERSION_ID'"}' \
  https://admin.root-cms.localhost/api/v1/sites/$SITE_ID/pages/$PAGE_ID/publish  # 200
# Hide a published page; the selected version is kept for showing it again.
curl -b /tmp/cms.txt -X POST \
  https://admin.root-cms.localhost/api/v1/sites/$SITE_ID/pages/$PAGE_ID/hide    # 200
# Preview a version without publishing; the link expires after PREVIEW_TTL.
curl -b /tmp/cms.txt -H 'Content-Type: application/json' -d '{"version_id":"'$VERSION_ID'"}' \
  https://admin.root-cms.localhost/api/v1/sites/$SITE_ID/pages/$PAGE_ID/preview  # 200
# Deleting a site is irreversible and cascades its domains and content:
# curl -b /tmp/cms.txt -X DELETE https://admin.root-cms.localhost/api/v1/sites/$SITE_ID
curl -I http://site-a.localhost                        # 308 to https://site-a.localhost/...
curl -o /dev/null -w '%{http_code}\n' https://admin.root-cms.localhost/api/internal/tls/allow  # 404
curl https://site-a.localhost/about                     # the published page with its type's fields
curl -o /dev/null -w '%{http_code}\n' https://site-a.localhost/missing  # 404
curl -o /dev/null -w '%{http_code}\n' https://site-a.localhost/assets/theme.css  # 404 until the theme lands
curl https://site-a.localhost/api/v1/nope              # 404 {"code":"not_found",...}
docker compose exec redis redis-cli ping               # PONG
docker compose exec db pg_isready -U root_cms -d root_cms
```

The public page proves the whole chain: DNS → Caddy → on-demand certificate
(asked from the backend) → host routing → Postgres → the published version's
title, SEO and variables. The certificate is issued by the internal CA, so a browser needs
the CA trusted.

`admin.<APP_DOMAIN>` answers `/healthz` from Caddy itself; its `/` is the admin
panel behind the login cookie. Public hosts are served by the backend renderer
once a site owns the host; only published pages resolve. Caddy asks the backend
before issuing a certificate, and
only hosts in `site_domains` are allowed — in dev and prod alike. A site created
through the API works without a Caddy restart; a host that belongs to no site
fails the TLS handshake and never reaches the backend. Dev certificates come
from the internal CA, so a browser needs that CA trusted.

## Database

Postgres is reachable only inside the compose network; use the container:

```bash
# owner: migrations and maintenance (image superuser)
docker compose exec db psql -U root_cms -d root_cms

# application role: what the backend runs as, RLS applies to it
docker compose exec db sh -c \
  'PGPASSWORD="$DATABASE_APP_PASSWORD" psql -h 127.0.0.1 -U "$DATABASE_APP_USER" -d "$POSTGRES_DB"'
```

The init scripts run once per empty volume: extensions `pgcrypto` and `citext`,
the app role `root_cms_app` and the grants for tables created later by
migrations. `docker compose down -v` empties the volume, so they run again.

The auth tables are a new Go baseline, not an in-place upgrade of `main`'s SQL
schema: a volume that already ran `main` has `users.password_hash` and the old
`sessions`, so start from an empty volume (or port the data with a bridge
migration) before running this branch against it.

Changing `DATABASE_PASSWORD` or `DATABASE_APP_PASSWORD` later does not change the
roles: passwords are applied only when the volume is initialized. Recreate just
the database volume instead of everything:

```bash
docker compose down
docker volume rm root-cms_db_data   # keeps caddy_data and the local CA
docker compose up -d
```

Backup and restore:

```bash
infrastructure/db/scripts/backup.sh           # → infrastructure/db/backups/<UTC timestamp>.dump
infrastructure/db/scripts/restore.sh <dump>   # destructive, asks for confirmation
infrastructure/db/scripts/restore.sh <dump> --yes
```

## Commands

| Task | Command |
|---|---|
| Start / update | `docker compose up -d` |
| Run the release image locally | `COMPOSE_FILE=docker-compose.yml docker compose up -d --build backend` |
| Stop | `docker compose down` |
| Stop and drop volumes (new CA, new database) | `docker compose down -v` |
| Logs | `docker compose logs -f caddy` |
| Validate compose | `docker compose config` |
| Rebuild one service | `docker compose up -d --build <service>` |

Ports are configurable so the environment can run next to other projects:

```bash
HTTP_PORT=18080 HTTPS_PORT=18443 docker compose up -d
```

In this mode open `https://admin.root-cms.localhost:18443/`. In prod the ports
must stay 80 and 443, otherwise ACME cannot validate the domain.

## Environment

| Variable | Default | Meaning |
|---|---|---|
| `BUILD_ENV` | `dev` | `dev` — dev domain and internal CA; `prod` — ACME |
| `APP_NAME` | `root-cms` | Compose project and container names (`<APP_NAME>-caddy`) |
| `APP_DOMAIN` | `root-cms.localhost` | Base domain: `admin.<APP_DOMAIN>` is the admin, others are sites |
| `ACME_EMAIL` | — | Required when `BUILD_ENV=prod` |
| `ACME_CA` | Let's Encrypt | ACME directory; use the staging URL to avoid rate limits |
| `BIND_IP` | `0.0.0.0` | Interface Caddy ports are published on |
| `HTTP_PORT` / `HTTPS_PORT` | `80` / `443` | Caddy external ports |
| `API_PORT` | `8080` | Backend upstream port |
| `APP_ENV` | `local` | Laravel Go environment |
| `APP_DEBUG` | `true` | Detailed error pages; `false` in prod |
| `APP_KEY` | — | Required; encrypts cookies and sessions (`base64:` + `openssl rand -base64 32`) |
| `INTERNAL_API_SECRET` | — | Required; shared secret for `/api/internal/tls/allow` |
| `PREVIEW_SECRET` | — | Required; signs short-lived version preview links (32+ chars) |
| `PREVIEW_TTL` | `15m` | Lifetime of a preview link, as a Go duration |
| `DATABASE_USER` | `root_cms` | Schema owner and migration role (image superuser) |
| `DATABASE_PASSWORD` | — | Required; password of `DATABASE_USER` |
| `DATABASE_NAME` | `root_cms` | Database name |
| `DATABASE_APP_USER` | `root_cms_app` | Backend runtime role, RLS applies to it |
| `DATABASE_APP_PASSWORD` | — | Required; password of `DATABASE_APP_USER` |
| `ADMIN_EMAIL` | — | Required; email of the first admin (created once) |
| `ADMIN_PASSWORD` | — | Required; password of the first admin, at least 12 characters |
| `REDIS_MAXMEMORY` | `256mb` | Cache memory limit; eviction is `allkeys-lru` |
