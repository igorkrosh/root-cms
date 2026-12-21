# AGENTS.md — Root CMS Infrastructure

## What it is

Environment for Root CMS: Caddy, Postgres, Redis, helper scripts.
`docker-compose.yml` lives in the repository root.

Status: on this experiment branch the compose environment runs Caddy, Postgres,
Redis and the Laravel Go backend, which serves the admin panel and the session
API; the separate worker and admin panel are gone. `main` has the working
system. The rest of this file describes the target state.

## Target structure

- `caddy/` — `Caddyfile` (one file for dev and prod), `entrypoint.sh` that
  turns `BUILD_ENV` into Caddy variables (TLS, logs, placeholder text), and
  `scripts/` with host-side helpers (`trust-caddy-ca.sh`, `.ps1` and
  `rotate-local-ca.sh`).
- `db/` — Postgres: `init/` (extensions and roles on first volume
  initialization), `scripts/` (`backup.sh`, `restore.sh`), `backups/` (dumps,
  not committed).
- `redis/` — `redis.conf` for the cache instance (no persistence: it holds
  rendered pages and counters only).
- `scripts/` — host-side helpers for the whole environment: `map-local-domain.sh`
  and `.ps1` (dev hosts to loopback), and `release-module.sh` (builds
  `backend/public/build` into a detached release commit tagged `backend/vX.Y.Z`
  without changing `main`).

## Routing and TLS

- Caddy is the only exposed entry point; `admin.<APP_DOMAIN>` proxies to the
  admin panel — the `frontend` on `main`, the same backend on this branch — and
  every other host proxies to the backend. `Host` is passed through unchanged:
  the backend resolves the site from it.
- `/api/internal/*` answers `404` on the public side; only Caddy reaches the
  internal API directly at `backend:<API_PORT>`.
- Custom domains: `on_demand_tls` with an `ask` endpoint
  (`http://backend:<API_PORT>/api/internal/tls/allow?secret=<INTERNAL_API_SECRET>`,
  Caddy appends `&domain=<host>`; `2xx` allows, anything else denies and the
  handshake fails). The backend answers only for hosts present in
  `site_domains`. The endpoint is on the internal network only and requires a
  shared secret from env; without it Caddy could be used to issue certificates
  for arbitrary domains. A failed ask fails closed: no backend, no new
  certificate. Dev and prod use the same rule — no `site_domains` row, no
  certificate; dev differs only in the issuer.
- Dev uses Caddy's internal CA (`local_certs`). `caddy/scripts/trust-caddy-ca.sh`
  (and `.ps1`) installs it on the host, `scripts/map-local-domain.sh` maps dev hosts
  to `127.0.0.1` (`APP_DOMAIN`, `admin.APP_DOMAIN` and extra hosts from
  arguments). Dev `APP_DOMAIN` is `root-cms.localhost`; `admin.<APP_DOMAIN>` and
  site hosts such as `site-a.localhost` resolve to loopback in modern browsers.
- The admin certificate is managed automatically in both modes, so the admin
  panel and `/healthz` work while the backend is down. Certificates live in the
  `caddy_data` volume: in prod it must persist, in dev `down -v` creates a new
  CA and the trust script has to run again.
- The internal CA signs with the host clock. A certificate issued while the
  clock runs ahead is "not yet valid" after NTP corrects it, and every new TLS
  connection fails (`ERR_CERT_DATE_INVALID`). The intermediate lives 90 days
  (`pki` in the Caddyfile) so renewals are rare;
  `caddy/scripts/rotate-local-ca.sh check|rotate` diagnoses and reissues the
  intermediate and leaves without touching the root or the host trust store.
  The host stays on NTP.
- External ports are `HTTP_PORT`/`HTTPS_PORT` (default `80`/`443`) so the
  environment can run next to other projects. Caddy listens on those ports and
  the HTTP→HTTPS redirect is explicit (`auto_https disable_redirects`) and
  `308`: the automatic redirect loses a non-standard `HTTPS_PORT`, and a `301`
  would turn a POST into a GET.
- `/healthz` is answered by the proxy itself; when the upstream is unavailable
  (502–504) it returns `503` with placeholder text. The compose healthcheck
  requests `https://admin.$APP_DOMAIN:$HTTPS_PORT/healthz` and validates TLS:
  in dev it first adds the local root to the container's CA bundle, in prod the
  ACME roots are already there. An invalid or expired certificate makes Caddy
  `unhealthy` even though the listener answers.
- `GET /api/healthz` is rewritten to the backend's `/healthz`; everything else
  under `/api` goes to the backend as is.
- `skip_install_trust` keeps Caddy from installing its CA anywhere; the host
  gets it from the trust script. Only the healthcheck adds the root to the
  container's own CA bundle, to validate the served chain.
- The container is named `<APP_NAME>-caddy`; scripts address the compose service
  `caddy`, not the container name.

## Database

- Image `postgres:18-alpine`; data in the `db_data` volume mounted at
  `/var/lib/postgresql` (18+ images keep data in a major-version subdirectory).
- The port is not published: access only from the `internal` network.
- Project variables are `DATABASE_USER/PASSWORD/NAME` (role and database
  `root_cms`) and `DATABASE_APP_USER/PASSWORD` (role `root_cms_app`); compose
  maps the first three to the image's required `POSTGRES_*` variables.
  `DATABASE_PORT` is for the backend only, the container has no published port.
- Schema lives in `backend/database/migrations`; `backend/db/migrations` keeps
  the schema being ported from `main`. Here are extensions
  (`pgcrypto`, `citext`, `db/init/001_extensions.sql`) and backups.
- Tenancy: RLS is enabled by the backend's migrations on every site-scoped
  table. Two roles are required: the migration role owns the schema, the
  application role is neither owner nor `BYPASSRLS`, and the tables use
  `FORCE ROW LEVEL SECURITY`. The application sets `app.site_id` per
  transaction; with no setting the policies match nothing. A single
  superuser connection would silently bypass tenancy — treat that as a bug.
  `root_cms` (the image superuser) runs migrations; the backend's runtime pool
  connects as `root_cms_app`, which the init script creates with
  `NOSUPERUSER NOBYPASSRLS` (`db/init/002_app_role.sql`). Because migrations
  create tables after init, the script also sets `ALTER DEFAULT PRIVILEGES` for
  tables, sequences and functions, so new tables are usable by the app role
  without another grant — RLS still filters every row.
- Backups: `db/scripts/backup.sh` and `db/scripts/restore.sh` run through
  `docker compose exec db`; dumps go to `db/backups/` and are gitignored.
  Restore drops existing objects, runs in one transaction and needs `--yes`
  when not interactive.
- `docker compose down -v` empties the data volume, so the init scripts run
  again on the next start. Passwords are applied only by that initialization:
  changing `DATABASE_*` in `.env` afterwards needs a role reset or a recreated
  volume (`docker volume rm <project>_db_data`, not `down -v`, which also drops
  the CA).
- RLS has to be verified from the application role, not from the owner.
- The backend's migrations run as the schema owner
  (`DATABASE_USER`/`DATABASE_PASSWORD`) and the application queries only
  through the application role.

## Cache

- Redis holds rendered pages, rate-limit counters and cache-invalidation
  signals. It is not a source of truth: losing it must cost performance, never
  data.
- Keys are prefixed `site:{id}:`; every purge is site-scoped.
- Not exposed outside the `internal` network; no volume persistence.
- Image `redis:8.12.0-alpine` with `redis/redis.conf`: no `save`, no
  append-only file, `allkeys-lru` eviction, `bind 0.0.0.0` and
  `protected-mode no` (clients are other containers, not loopback). The limit
  comes from `REDIS_MAXMEMORY` (default `256mb`) and is passed on the command
  line, after the config file.
- No password: the `internal` network is the trust boundary. A compromised
  container can read or flush the cache and reset rate-limit counters; it holds
  no tenant data of its own, so this is accepted.
- Healthcheck is `redis-cli ping`; a restart empties the cache.

## Compose

- Services: `caddy`, `db`, `redis`, `backend`. The Laravel Go `backend` serves
  the API, the admin panel (Inertia), the public renderer and the queue worker
  from one binary; `sessions` live in Postgres, the cache and rate limits in
  Redis, and the queue is inline until the roll-out port.
- Only `caddy` publishes ports. Everything else is on `internal`.
- Shared env: `APP_NAME`, `APP_DOMAIN`, `BUILD_ENV`, `API_PORT`, `HTTP_PORT`,
  `HTTPS_PORT`, `DATABASE_*`, `REDIS_*`, `ADMIN_EMAIL`, `ADMIN_PASSWORD`,
  `INTERNAL_API_SECRET`.
- The backend runs as `DATABASE_APP_USER`; migrations run as the owner through
  `docker compose run -e DATABASE_URL=...` (see the backend `AGENTS.md`).
- `ADMIN_*` bootstraps the first admin only while no active admin exists;
  changing it later has no effect.
- The backend image is built from source; there is no source mount.

## Conventions

- Schema migrations are NOT here; the Go migrations live in
  `backend/database/migrations`. The SQL files in `backend/db/migrations` are
  kept from `main` as the port reference, not run by this backend.
- Secrets and passwords only through env; never hardcode them in configs.
- Scripts are bash with `set -euo pipefail`; they are idempotent.
- Only Caddy faces outward; backend, db and redis stay on the `internal`
  network.
- Changing a service's configuration means updating this file, `.env.example`
  and `docs/architecture.md`.

## Skills

- Docker/Compose: `docker-patterns`.
- Multi-stage Dockerfiles: `multi-stage-dockerfile`.
- Postgres (`db/`, RLS, backups, init scripts): `postgresql-table-design`,
  `postgresql-code-review`.
- Otherwise the table in the root `AGENTS.md` applies.
