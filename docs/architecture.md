# Architecture

How Root CMS is put together: one entry point, one Go binary with three roles,
Postgres as the source of truth. The content model and the agent guide are
planned (`content-model.md`, `agents.md`); decisions and their reasoning live in
[adr/](adr/).

Status: only Caddy and the compose skeleton are implemented. Everything marked
"planned" appears with the implementation.

## Containers

| Container | Role | Status |
|---|---|---|
| `caddy` | The only exposed entry point: TLS and host routing | implemented |
| `backend` | `cmd/api` — REST API and public renderer; `cmd/mcp` is built from the same image | planned |
| `worker` | `cmd/worker` — background jobs (river, Postgres) | planned |
| `frontend` | Admin panel (Next.js) | planned |
| `db` | Postgres 18, the source of truth | planned |
| `redis` | Rendered pages, rate limits, invalidation | planned |

`backend`, `worker` and `mcp` share one image and differ only by command.
Only `caddy` publishes ports; every other service lives on the `internal`
compose network.

## Request flow

Caddy routes by `Host` and passes the header through unchanged — the backend
resolves the site from it.

```
client ──► caddy :80/:443
             ├─ http://<any>            → 308 https://<same host>:<HTTPS_PORT>
             ├─ admin.<APP_DOMAIN>      → /api/* backend, everything else frontend
             └─ <any other host>        → backend (public rendering, agent API)
```

- `/api/internal/*` is answered `404` on the public side. Caddy reaches the
  internal API (`/api/internal/tls/allow`) directly at `backend:<API_PORT>`
  over the compose network, where the host router never sees it.
- `GET /healthz` is answered by Caddy itself and does not depend on upstreams.
  `GET /api/healthz` is rewritten to the backend's `/healthz`.
- When an upstream is unavailable (502–504) Caddy returns `503` with a
  placeholder text; other errors keep their status.
- The HTTP→HTTPS redirect is explicit (`auto_https disable_redirects`), because
  Caddy's automatic redirect loses a non-standard `HTTPS_PORT`. It is `308` so
  that a method is never downgraded to `GET`.

## Host resolution (planned)

The backend normalizes `Host` (lowercase, port stripped, punycode), looks it up
in `site_domains` and puts the site in the request context. An unknown host is
`404` from the resolver, before any site data is loaded.

## TLS

Two sources, one Caddyfile; `BUILD_ENV` picks the mode in
`infrastructure/caddy/entrypoint.sh`.

| | dev (`BUILD_ENV=dev`) | prod (`BUILD_ENV=prod`) |
|---|---|---|
| Issuer | Caddy internal CA (`local_certs`) | ACME, `ACME_CA`, `ACME_EMAIL` |
| `admin.<APP_DOMAIN>` | internal, issued at startup | ACME, issued at startup |
| Other hosts | internal, on demand | ACME, on demand |
| Hosts of trust | `trust-caddy-ca.sh` / `.ps1` | public CA, nothing to install |
| Ports | any `HTTP_PORT`/`HTTPS_PORT` | 80 and 443 |

- `admin.<APP_DOMAIN>` is managed automatically, so the admin panel answers
  even while the backend is down.
- Every other host gets an on-demand certificate, and only after the backend
  allows it. A site added to `site_domains` needs no Caddyfile change and no
  restart; a removed site stops renewing and its certificate expires.
- Certificates live in the `caddy_data` volume. In prod it must be persistent:
  a wiped volume means re-issuing everything and hitting ACME rate limits.
  In dev `docker compose down -v` creates a new CA, so the trust script has to
  run again.
- `skip_install_trust` is set: the container's trust store is irrelevant, the
  CA is installed on the host where the browser runs.
- Both HTTP-01 and TLS-ALPN-01 are available in prod; ports must stay 80/443.

### On-demand TLS contract (planned backend side)

Caddy asks the backend before issuing a certificate for an unknown host:

```
GET http://backend:<API_PORT>/api/internal/tls/allow?secret=<INTERNAL_API_SECRET>&domain=<host>
2xx → issue, anything else → deny (the TLS handshake fails)
```

The endpoint answers only for hosts present in `site_domains`, is reachable
only on the `internal` network, and compares `secret` with
`INTERNAL_API_SECRET`. Without the secret Caddy could be used to issue
certificates for arbitrary domains. A failed ask fails closed: no backend, no
new certificate.

## Health checks

| Service | Check |
|---|---|
| `caddy` | `https://admin.<APP_DOMAIN>:<HTTPS_PORT>/healthz` → `200 {"status":"ok"}` |
| `backend` | `GET /healthz` inside the container; exposed as `/api/healthz` |
| `frontend` | `GET /healthz` inside the container |
| `db` | `pg_isready` inside the container |

## Configuration

Secrets come only from env; `.env.example` lists every key and `.env` is
gitignored. Local setup and the env table: [guides/local-dev.md](guides/local-dev.md).
Deploy guide is planned (`guides/deploy.md`).
