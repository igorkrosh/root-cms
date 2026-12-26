# AGENTS.md — Backend

## What it is

The Laravel Go application that replaced the Go API and the Next.js admin panel.
One binary serves the REST API, the Inertia admin panel, the public renderer and
the queue worker.

Framework: `go.laravel.com` (MIT), built on `net/http`. Its version-matched
Markdown documentation ships in the module: read it through the
`writing-laravel-go-apps` skill and its script, run from `backend/`:

```bash
../.agents/skills/writing-laravel-go-apps/scripts/docs-path.sh
```

Never guess a framework API from Laravel PHP or another Go framework. The skills
under `.agents/skills/` are written for a plain Laravel application: the rules in
this file win wherever they differ. Laravel Boost and its MCP server are PHP
only; Laravel Go has no MCP server, the bundled docs and skills are the
replacement.

## Skills

The root `AGENTS.md` table maps skills to tasks; every backend task starts with
`writing-laravel-go-apps` and `laravel-go-best-practices`, then adds the skill
for the area: `auth-and-authorization`, `database-and-models` +
`laravel-go-database`, `validation-and-input`, `queues-and-workflows`,
`inertia-frontend` + `laravel-inertia-react` + `heroui-react`,
`testing-laravel-go-apps` + `laravel-go-testing`, `upgrading-laravel-go`.
Go code and tests also need the `golang-*` skills.

## Status

The admin panel and its content domain: `users`, `roles`, `permissions`,
`user_roles`, `role_permissions`, `sessions`, `sites`, `site_domains`,
`memberships`, `pages`, `page_versions`, `page_types`, `page_type_versions` and
`files` are migrated. Login, logout, the
session and the dashboard work over the framework's session middleware with
database-driven permissions, a rate limit and the first admin created by
`./app admin:bootstrap`. The panel is Inertia + React + HeroUI v3 and follows
the previous admin's chrome: a 300px sidebar with the site switcher, grouped
navigation (unported entries marked “Soon”), scrollable content with breadcrumbs
and a mobile drawer, a user menu with the light/dark/system theme and sign-out,
and a `/profile` placeholder. The sites prop travels with every page from the
Inertia share, so the switcher and the breadcrumbs need no request of their own.
`/login` renders the sign-in page, `/` is the dashboard behind `admin:access`,
`/sites` lists the sites the session can access, `/sites/{site}` manages a site,
its theme and its domains through modals, and `/sites/{site}/pages` lists the site's pages
in a table with pagination while the page view edits a version, forks it,
publishes, hides and deletes it. A page pins a site-scoped type at
`/sites/{site}/page-types`; a type names a code layout and its typed variables,
the list creates one by name, and `/sites/{site}/page-types/{type}` holds the
editor: a settings card for the name and layout, a table of typed variables with
reordering and the versions of the type. A version can be edited in place, forked
and rolled out to every page that follows the active version, forced on every
page, or pinned on one page. `docker compose up -d` runs the Go and Vite development
servers (`docker-compose.dev.yml`, selected by `COMPOSE_FILE` in `.env`): air
rebuilds and restarts the server and the queue, Vite serves the panel, and
Caddy proxies its modules and HMR socket over the admin host. Caddy's
on-demand TLS ask
(`/api/internal/tls/allow`) allows only hosts in `site_domains`; it requires the
shared `INTERNAL_API_SECRET` and compares it in constant time. Every screen and
action is one handler with two
faces: Inertia props for the panel and JSON for the API (`/api/v1/*`), with
`api/openapi.yaml` as the contract.

Site-wide variables live in `site_variables` (one row per site, same typed
definitions as page-type variables, values validated by the shared variable
rules) and are edited at `/sites/{site}/variables`. Saving is live, without
versions or publishing, and every public layout receives them as `.Globals`
keyed by variable key. Page-type variables and global variables share the
definition and value validation in `actions`; the panel shares the variable
definition and value editors under `resources/js/components/variables/`.

Page types are implemented and their structure is versioned: a type stores a
name and an `active_version_id`, each version stores a name, an optional comment,
a registered layout and
`{key,label,type,default,group,settings}` variables (a non-empty `group` keeps
adjacent top-level variables together, and the panel shows each group as a side
tab), a page pins one type
(`pages.type_id`) and may pin one of its versions (`pages.type_version_id`), and
a page version stores the values in `page_versions.variables`. The public
renderer reads the effective version (the pin or the active one) and renders a
variable's `default` when the version has no value for its key; an explicit
empty value stays empty. A theme is a directory of Laravel views and public
assets under `backend/theme/<name>/` or `EXTENSIONS_DIR/themes/<name>/`;
`support/themes` discovers them and `GET /api/v1/themes` lists them. Each site
stores `sites.theme` (default `default`, chosen in site settings). A layout is
any top-level view under a theme's `layouts/` (a `_` file name is a hidden
partial, an optional `{{/* title: … */}}` comment localizes the panel name);
`GET /api/v1/sites/{site}/layouts` lists the site's theme layouts and validates
page types against them. The public renderer uses the site's theme, falls back
to the theme's `base` when a layout is missing and to the built-in `default`
when the theme is unavailable, and serves theme assets under
`/vendor/themes/<name>/`. Variables
are `text`, `textarea`, `number`, `select`, `image`, `file` or `array` (a
textarea is multiline text validated like `text`, shown as a textarea in the
panel): a number is a decimal string with optional inclusive `min`/`max` and a
`step` from zero (`1` means whole numbers); a select stores one of
`settings.options` (`{value, label}` pairs) and renders the chosen value in
`Value` and its label in `Alt`; an image is a file with an image content type and no settings; a file
stores a file id and `settings.extensions` lists its accepted extensions (empty
accepts any safe file, active content like HTML/JS/SVG/XML is always rejected);
an array stores a list of objects with `settings.maxItems` (default 100) and
`settings.fields` (ordered scalar `text`/`textarea`/`number`/`select`/`image`/`file` fields, no
nested arrays). Page values are validated against the variable; files and
nested array item files must belong to the site. Files:
`POST /api/v1/sites/{site}/files` stores any safe file up to 8 MiB (SVG only
after the drawing-only allowlist) on the public disk under
`storage/app/public/files/`, and `PATCH …/files/{id}` renames it; the panel
uploads through the same endpoints. The public renderer expands array items
(`Items` with ordered `Fields`) and resolves nested file ids to URLs. More kinds
add their options to `settings`; blocks, rich text and the component renderer
are not ported. Saved versions can be opened through signed preview links:
`POST /api/v1/sites/{site}/pages/{page}/preview` returns
`https://<site-host>/_preview/<token>`; the public renderer validates the
HMAC-SHA256 token (`support/preview`, `PREVIEW_SECRET` env), enforces the
`preview.ttl` setting (15m fallback), renders the named version regardless of
page status with `no-store`/`noindex`/`no-referrer`, and returns 404 for
invalid, expired or foreign-site tokens. Layouts receive `.Preview`.
Workspace-wide settings live in `settings` (`name`, unique `key`, `value`,
`category`) and are managed at `/settings` by accounts with `settings:manage`;
the table searches `name` and `key`, filters by category and paginates. The
settings are platform data without a site scope. Settings are overrides over
defaults in code: delete a row and the code falls back to its default; secrets
never live in settings. The seeded `preview.ttl` setting overrides the preview
link lifetime (`15m` by default); `PREVIEW_SECRET` stays in env. Users are
managed at `/users`
by accounts with `users:manage`. Two roles are
predefined: `admin` manages the panel and holds every permission; `user` is a
public-site account for site features such as comments, has no admin
permissions and cannot sign in to the panel. The table lists email, role,
status and lets an administrator create accounts and edit email, role, password
and blocking. The last active administrator cannot be demoted or blocked, and
nobody can block their own account. A new password or a block ends the
account's existing sessions. Tokens and Settings are “Soon”.

`backend/` is the importable module `github.com/igorkrosh/root-cms/backend`.
`cms.Run` / `cms.Options` are its public entry point: a client binary compiles the
core together with `go.laravel.com` extension packages. The Inertia/Vite build
is embedded from `public/build` (`public/embed.go`, `support/frontend`) and
served at `/vendor/root-cms/`; the admin host no longer needs `public/` beside
the binary. Client themes load from `EXTENSIONS_DIR/themes` (default
`extensions`) through `support/themes` and replace built-in themes by name;
generic public assets load from `EXTENSIONS_DIR/public` through
`support/extensions`.

The auth and content tables are a new baseline for this Go application, not an
in-place upgrade of the previous SQL schema: a volume that already ran
the previous implementation has the old tables (`users.password_hash`,
`sessions`, `sites`, `pages`), so recreate the volume (or write a bridge
migration) before running the app against it.

The previous implementation is in the git history.

## Layout

- `main.go` → `cms.Run()`.
- `cms/` — public package for client binaries: appends compile-time extensions
  to the core options.
- `public/` — embedded Vite build (`public/build`) and favicon; `public/embed.go`
  exports them to the binary.
- `bootstrap/app.go` — routes, middleware, drivers, migrations, commands,
  services and the core packages (frontend assets, extensions directory).
- `routes/` — `web.go`, `api.go`, `channels.go`.
- `handlers/` — one package per resource (`users`, `sites`, `sitedomains`,
  `pages`, `pageversions`, `pagepublications`, `pagetypes`,
  `pagetypeversions`, `sitevariables`, `files`, `themes`, `layouts`, `tlsallow`,
  `public`, `auth`);
  each action
  serves the panel and the API, except `public`, which serves site hosts.
- `actions/` — the multi-step domain operations (`users.go`, `sites.go`,
  `pages.go`, `page_types.go`, `site_variables.go`, `variables.go`,
  `files.go`) and their SQL; every site-scoped query runs inside
  `support/tenant`.
- `support/` — shared plumbing: `tenant` applies the RLS scope in a
  transaction, `api` holds the JSON error body and the Inertia/API face check,
  `themes` discovers built-in and extension themes, resolves a site's layouts
  and mounts theme views and assets; `frontend` mounts the embedded Vite build
  and renders its tags; `extensions` loads `EXTENSIONS_DIR/public`; `svg`
  validates an SVG upload against a drawing-only allowlist.
- `models/`, `jobs/`, `listeners/`, `events/`, `services/` — plain Go packages
  the framework discovers through `bootstrap`.
- `database/` — migrations, factories, seeders, schema dumps.
- `resources/` — `js/pages/` (Inertia pages: `Auth/Login`, `Dashboard`,
  `Profile`, `Users/Index`, `Sites/Index`, `Sites/Show`, `Pages/Index`,
  `Pages/Show`, `PageTypes/Index`, `PageTypes/Show`, `Variables/Show`,
  `Error`),
  `js/layouts/Admin.tsx`, `js/shared/` (`types.ts`, `paths.ts`,
  `ui/` — the sidebar, page header, site switcher, user menu, navigation and
  theme helpers it shares with the pages), `js/components/` (`FormError`,
  `Flash` shows the session `status` flash as a toast and mounts once per
  layout, `users/` holds the create and edit user modals, `variables/` holds
  the shared variable definition and value editors, `sites/`, `pages/` and
  `page-types/` hold the tables, the version lists, the type editor and the
  create modal), `js/app.tsx`,
  `css/app.css` (Tailwind v4 + HeroUI styles), `views/app.html` (root view and
  the pre-paint theme script) and `views/public/not_found.html`.
- `tests/` — `tests.New(t)` sends a request through the real routes and
  middleware.

## Commands

Run from `backend/`:

| Task | Command |
|---|---|
| Build assets | `npm install && npm run build` |
| Build the binary | `npm run build && go build -o app .` (the panel assets are embedded) |
| Tests | `npm run build && go test ./...` (the pages need the Vite manifest; needs `DATABASE_URL`, tests create `laravel_test_<n>`) |
| Dev server, queue, Vite | `docker compose up -d` (the dev overlay in `.env`); `laravel dev` or `npm run dev` on a host with Go and Node |
| Migrations | `go run . migrate` in the dev container, `./app migrate` in a release image (as the schema owner) |
| First admin | `go run . admin:bootstrap` in the dev container, `./app admin:bootstrap` in a release image |
| List routes | `laravel route:list` |
| Containers | `docker compose up -d --build backend` (from the repository root) |

Migrations run as the schema owner and the bootstrap as the app role from the
repository root. The dev overlay hides the image's `./app` behind the source
mount, so these commands use `go run .`; a release image runs `./app` instead:

```bash
set -a; . ./.env; set +a
docker compose run --rm -e DATABASE_URL="postgres://$DATABASE_USER:$DATABASE_PASSWORD@db:5432/$DATABASE_NAME?sslmode=disable" backend go run . migrate --force
docker compose run --rm backend go run . admin:bootstrap
```

## Authentication

- The framework's `auth.Session[models.User]` middleware runs on the web and the
  API stacks: `/api` reuses the web cookie and session stack (CSRF stays
  web-only; the JSON API never carried a token).
- `models.Users` embeds `auth.ModelUsers` and hides inactive accounts; the
  framework's password hashing (bcrypt) writes `users.password`.
  `models.User` implements `auth.Authenticatable` (`AuthIdentifier`,
  `AuthPassword`, `AuthRememberToken`): the framework reads those methods, not
  the fields by name, and the compiler stops a user type that lacks one.
- Permissions live in Postgres (`users` → `user_roles` → `role_permissions` →
  `permissions`) and are read on every request; the panel follows a revoked
  permission without a re-login. `types:manage` guards page-type writes and the
  migration grants it to the `admin` role; choosing a type or type version and
  filling its variables stays with `content:write`. `users:manage` guards the
  Users page and its API. The seeded `user` role has no permissions, so public
  site accounts cannot enter the admin panel.
- `handlers/auth` owns both faces: `/api/auth/*` answers the JSON contract
  (400/401/403/429 shapes, `Cache-Control: no-store`), `/login` and `/logout`
  answer the panel (a redirect, or validation errors). One handler, two route
  aliases, no duplicated logic.
- `bootstrap/errors.go` renders every `/api` error as `{code, message}` (and
  validation `problems`), including framework errors such as
  `auth.Authenticate`, the API 404 fallback and body parsing. Web and Inertia
  errors keep the framework's rendering, except a CSRF token mismatch on an
  Inertia request: that is matched by error (`ErrCSRFTokenMismatch`, never by
  status) and sent back to the form with a `status` flash.
- Inertia posts a JSON body with `Accept: application/json`, so `ExpectsJSON`
  alone would send the panel to the API face. The face is `jsonFace`:
  `ExpectsJSON && X-Inertia == ""` — the same header the framework checks before
  it reroutes a CSRF mismatch. A CSRF mismatch answers `403` with
  `X-CSRF-Error: token-mismatch` (there is no `419` in the framework), and a
  same-origin submit passes without a token. The body is parsed by content type,
  never by face: the panel posts JSON through Inertia.
- A failed login through Inertia answers `422` with `errors`, which the client
  shows on the form; a plain (non-Inertia) form post gets a redirect back with
  the same errors. A successful one redirects to `/`.
- The login limit is 20 per 15 minutes per account, counted before the password
  check; a successful login clears it. An unknown email costs the same bcrypt
  comparison as a wrong password (`auth.Validate`).
- `m.Proxies = []string{"*"}` is set because only Caddy reaches the application
  on the internal network: without it, absolute URLs are `http` and every admin
  shares Caddy's address as the rate-limit key.
- Sessions are rows in `sessions` (framework database driver); the cookie is
  `cms_session`, Secure, SameSite=Lax, 7 days. Signed-in panel and API responses
  carry `Cache-Control: no-store`.
- `ADMIN_EMAIL`/`ADMIN_PASSWORD` are read from the process environment by
  `admin:bootstrap`; it creates an admin only while none is active, requires a
  12-character password, and promotes an existing account instead of failing on
  the unique email. Logout is idempotent, including over `/api`.

The module path is `github.com/igorkrosh/root-cms/backend`; internal packages import it by that path. Client repositories depend on it by version and call `backend/cms`.

## Rules

Root invariants still apply; where the framework changes them, the replacement
is written into this file in the same commit.

- Tenant isolation: every content query runs through `db.Transaction` with
  `SET LOCAL app.site_id` (and `app.host` / `app.user_id` where the policies
  need them); the runtime role is never the schema owner. A query without the
  scope is an incident.
- Content is data: nothing in the database is compiled or interpreted.
- Explicit publishing, attribution, sanitized HTML and forward-only migrations
  are unchanged; migrations run as the owner (`./app migrate`), the server runs
  as `DATABASE_APP_USER`.
- One implementation, two faces: every admin action goes through one handler;
  Inertia answers the browser and JSON answers agents. A second endpoint for the
  same action is a bug.
- The REST contract stays `api/openapi.yaml`; generated types land in `backend/`.
- Secrets only from env.
