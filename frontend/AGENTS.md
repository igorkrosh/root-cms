# AGENTS.md — Root CMS Frontend (admin panel)

## What it is

Admin panel of Root CMS: sites and domains, page editor built from typed blocks,
page templates, media, publishing, API tokens and users. Stack: React 19 + Next.js 16
(App Router, SSR) + TypeScript 6.0.3, markup JSX/TSX, styles Tailwind CSS v4,
UI kit HeroUI v3, themes next-themes, server data TanStack Query, client state
Zustand. Feature-first structure.

Status: the login page, the session gate, `proxy.ts` and the API client work
against the real auth API: only users with `admin:access` can sign in, the
session is the httpOnly `cms_session` cookie, and the panel redirects to
`/login` without it. The admin shell has a sidebar: site switcher, navigation,
settings and the user menu with profile, theme and sign out, in a drawer on
narrow screens. The content column has a sticky header with breadcrumbs.
Sites work against the real API: the list, the create modal and the site page at
`/sites/<id>`, where the name, domains and deletion are managed; the sidebar
switcher reads the same list. Pages work: the HeroUI table at
`/sites/<id>/pages` with the page author, server-side pagination
(`limit`/`offset`, `total`) and row actions (edit, open publicly in a new tab,
hide/show, delete), and the editor at
`/sites/<id>/pages/<pageID>?version=<versionID>` with schema-generated block
forms, explicit save into the selected version, fork, roll-out, hide/show,
preview and conflict handling. Page templates work: the list at
`/sites/<id>/templates`, the editor at `/sites/<id>/templates/<templateID>` with
immutable structure versions, removed-slot restoration, usage, a delete guard and
background roll-out progress; a page is created from a template and its block
structure is then locked. `/profile` is a placeholder,
and media, tokens and users are still the target state. Versions can be
previewed through short-lived signed links without publishing. The admin is a pure API
client: it holds no business logic that the API does not expose (see the
invariants in the root `AGENTS.md`).

## Target structure

Domain in `features`, screen composition in `app`/`views`/`layouts`, platform in
`shared`. Dependencies point strictly down:
`app/` → (`views/`, `layouts/`) → `features/` → `shared/`.

```
frontend/
├── app/                        # App Router: route files only
│   ├── layout.tsx              # → layouts/root
│   ├── providers.tsx           # providers (composition root)
│   ├── globals.css             # Tailwind (@theme) + @heroui/styles
│   ├── healthz/route.ts        # platform liveness route
│   ├── (auth)/
│   │   ├── layout.tsx          # → layouts/auth
│   │   └── login/page.tsx      # → views/auth/login
│   └── (admin)/
│       ├── layout.tsx          # → layouts/admin (sidebar, site switcher)
│       ├── page.tsx            # → views/dashboard
│       ├── profile/page.tsx    # → views/profile (placeholder)
│       ├── sites/page.tsx      # → views/sites (sites, domains, membership)
│       ├── sites/[siteID]/
│       │   ├── layout.tsx      # site context + permission gate
│       │   ├── pages/page.tsx  # → views/pages
│       │   ├── pages/[pageID]/page.tsx # → views/page-editor
│       │   ├── templates/page.tsx     # → views/templates
│       │   ├── templates/[templateID]/page.tsx # → views/template-editor
│       │   ├── media/page.tsx        # → views/media
│       │   ├── tokens/page.tsx       # → views/tokens
│       │   └── settings/page.tsx     # → views/site/settings
│       └── users/page.tsx      # → views/users
├── views/                      # screen layer: composition of features
├── layouts/                    # shells (root, auth, admin)
├── features/                   # domain slices; never render a route
│   ├── auth/  user/            # login, session, RBAC, users
│   ├── site/                   # sites, domains, membership, theme, custom CSS
│   ├── page/                   # pages, versions, publish, preview
│   ├── content/                # component schema, block list, props forms
│   ├── media/                  # uploads, asset metadata
│   └── token/                  # agent API tokens and scopes
├── shared/{ui, api, lib, config, types}
├── public/
├── proxy.ts                    # route protection (cookie session, Next.js 16)
├── next.config.ts  package.json  tsconfig.json
├── postcss.config.mjs  eslint.config.mjs  vitest.config.mts
└── entrypoint.sh  Dockerfile  .dockerignore
```

Inside a feature: `index.ts` (public contract), `components/` (widgets), `api/`
(requests, DTOs, query keys), `hooks/`, `model/` (types and logic), `store/`
(Zustand when needed); tests alongside.

Layers:

- `app/` — route files (`page`, `layout`, `loading`, `error`, `route`) and
  providers; wiring only, no logic.
- `views/` — one screen per route, composed from features and `shared/ui`.
  `views` does not import `layouts`.
- `layouts/` — shells. `layouts` does not import `views`.
- `features/` — domain; exports widgets/hooks/api through `index.ts`; never
  renders a route.
- `shared/` — platform without business logic.

Boundaries are enforced by `eslint-plugin-boundaries`.

## Commands (from frontend/)

| Task | Command |
|---|---|
| Install dependencies | `npm ci` |
| Dev server | `npm run dev` |
| Build | `npm run build` |
| Run the build | `npm run start` |
| Linter | `npm run lint` |
| Type check | `npm run typecheck` |
| Tests | `npm run test` |
| Generate API types | `npm run gen:api` |

`npm run gen:api` regenerates `shared/api/types.gen.ts` from
`api/openapi.yaml`. It runs `openapi-typescript` through `npx` with a pinned
version, because the released tool declares a TypeScript 5 peer and this
repository pins TypeScript 6.0.3.

## API client

- `api/openapi.yaml` in the repository root is the contract. TypeScript types in
  `shared/api/types.gen.ts` are generated from it with `npm run gen:api` — do not
  edit them by hand.
- Requests go through `shared/api` with `credentials: "include"` (admin cookie);
  tokens never live in browser storage.
- Query keys and DTO ownership belong to the feature's `api/`; components do not
  build URLs.
- Errors are shown from the API's `{code, message, pointer}` shape; field errors
  are mapped to the matching form field by `pointer`, the rest to `FormError`.
- Every mutation that the API marks idempotent sends a generated
  `Idempotency-Key`; the key is stable across retries.

## Page editor

- The editor is split into three tabs: General, Content (the block list) and
  Versions (the version list). General is a two-column layout: version name,
  title, path and SEO on the left; page status and the danger zone in a 320px
  sidebar on wide screens, stacked below on narrow ones. The page-status sidebar
  uses the same 300px column as the block order in Content. The header with
  the page status and the Save, Preview, Create version and Publish actions stays
  above the tabs, so every action is reachable from every tab; tabs hold no state
  of their own and are not reflected in the URL.
- The block list is the page: add, remove, reorder (up/down buttons), duplicate.
  Each block is a numbered card with a collapsible body and an optional `Block
  label`; when set, the label is the title and the component title is the
  secondary line. A `Block order` sidebar on the right repeats the order and
  holds the tooltip actions (up, down, duplicate, delete); clicking a row
  scrolls to and expands its card.
  Adding a block uses one dashed “Add block” dropdown at the end of the list.
  Reordering uses the block `id`, never the index. `features/content` owns the
  block list, props forms and schema helpers; the editor view composes it with
  `features/page`.
- When the edited version is pinned to a page template, the block list locks
  its structure: no add, remove, reorder or duplicate, and no “Add block”
  dropdown. The header says which template fixes the structure. Props forms and
  the block label stay editable; the server rejects any structural change.
- A free-form version keeps the full editor: add, remove, reorder with the
  up/down buttons, duplicate, and the “Add block” dropdown.
- Props forms are generated from the component JSON Schema served by
  `GET /api/v1/components`. No per-component form is hand-written; a new
  component appears in the editor automatically. The form supports strings
  (including `format: textarea` and enums), numbers, booleans and nested
  objects; an unsupported shape falls back to a JSON editor.
- Unknown component types in a version are shown as read-only with a warning; the
  editor must never silently drop blocks it does not understand.
- The editor is version-scoped. The URL carries `?version=<versionID>`; without
  it the editor selects the most recently updated version and replaces the URL.
  There is no implicit draft: every save, publish, preview and delete names the
  version. The header shows the page title and the version name (`Editing
  "<name>"`); the name identifies the version, is editable in General and is
  saved with the content. The `revision` optimistic-lock counter is internal
  and is never displayed: the live badge belongs to the version line, not the
  page title. The selected version is loaded by id, so it may sit on any page of
  the versions table.
- Save is explicit. Typing changes only local state; nothing is written until
  the Save button or Ctrl/Cmd+S. The header shows Saved / Unsaved changes /
  Saving / Conflict. `revision` drives optimistic locking; a `409
  version_conflict` stops saving and shows the Reload / Save my copy as a new
  version actions. The second creates a new version from the local content and
  selects it. Reloading or closing the browser with unsaved changes asks for
  confirmation, and switching to another version warns before losing them.
- Editing the version the page rolls out changes the public site immediately.
  The editor shows a "Live version" badge and warning; forking is the way to
  prepare changes off the live site. Rolling out and the header Fork are disabled
  while dirty or saving, so they never use stale content; the version list forks
  what the server already has. A live version has no roll-out action: the button
  is hidden. Page visibility (Hide/Show) lives in the Page status card, not in
  the header, which only rolls out the selected version.
- `VersionList` is a borderless table under a `Versions` heading with the New
  version button on the same row. Columns: name/title, author (email and actor
  kind), status (`Live`, `Last live`, `Editing`), updated time and icon actions
  with tooltips. It is paginated server-side (10 per page) and can edit, fork,
  preview, roll out and delete. The selected version cannot be deleted; that is
  the only protection. Creating a blank version and forking use the same
  `CreateVersionButton`.
- Preview asks the API for a short-lived signed link for the selected version and
  opens it in a new tab. The editor opens the tab synchronously before the
  request so a popup blocker does not eat it. The link is a bearer token and
  expires; it is not an access check.
- Background image upload goes through `features/media`; the editor stores only
  media IDs in props.

## Templates

- The list at `/sites/<id>/templates` is server-paginated (20 per page) and opens
  the editor at `/sites/<id>/templates/<templateID>`.
- The editor has `Structure` and `Versions` tabs; `?tab=versions` opens the
  Versions tab directly. Structure holds the name, the version name, the code
  layout (a `Select` fed by the layouts in `GET /api/v1/components`) and the
  ordered slots: component type and an optional label, no props. Save appends an
  immutable version; pages that pin an older version are unchanged until a
  roll-out.
- `Removed slots` lists slots from earlier versions that the current version no
  longer contains. Restore appends the slot with its original `slot_id`; the
  next roll-out moves the page content back from the inactive pool.
- Versions starts with a “Roll out the current version” card, then a
  server-paginated table (10 per page) of immutable versions: name/short id,
  layout, slot count, pinned page versions, author and created time. It marks the
  `Current` version and offers `Compare`, `Set current` and `Roll out` per row.
  `Set current` moves the pointer only; `Roll out` queues the background repin
  for every bound page and polls `GET .../rollouts/{rolloutID}` while it is
  queued or running. Only one roll-out per template is active; all roll-out
  actions are disabled while the draft is dirty.
- `Compare` renders `current → selected` by `slot_id`: layout, added, removed,
  moved, type and label changes. It is disabled on the current row.
- The page editor shows the pinned template version and marks it `current` or
  `older than current`. Its template link opens `?tab=versions`; when the pin is
  behind, a warning card explains that the roll-out applies to every bound page.
- A template used by any page cannot be deleted; the danger zone explains it and
  disables the button. The API's `409 template_in_use` is the guard.
- The page list's create modal offers a template selector or “Free structure”.
  A templated page starts in the template order with the component examples.
- `features/content` owns page templates, the locked block list and the props
  forms. The page editor view composes them with `features/page`.

## Markup and styles

- Markup is JSX/TSX; classes are Tailwind utilities inline in `className`.
- Tailwind v4 is configured in CSS: tokens live in `@theme` inside
  `app/globals.css`; no `tailwind.config.js`.
- Base font — Inter via `next/font/google` (`--font-inter` in `app/layout.tsx`),
  wired into Tailwind as `--font-sans` in `app/globals.css`; no webfont `<link>`
  and no runtime request to Google. The font is downloaded during `next build`,
  so the build needs network access.
- Import order in `globals.css`: `@import "tailwindcss";` then
  `@import "@heroui/styles";`.
- No SCSS.

## UI kit (HeroUI v3)

- HeroUI (`@heroui/react`) with `@heroui/styles`.
- **Tailwind CSS v4 is required**; HeroUI v3 does not work with v3.
- **No provider needed**: components work out of the box. Add providers only
  where required (`I18nProvider`, `Toast.Provider`).
- **Compound components**: dot notation (`Card.Header`, `Modal.Dialog`,
  `Tabs.Tab`).
- **Handlers use `onPress`**, not `onClick` (accessibility).
- Variants are semantic (`primary`, `secondary`, `tertiary`, `danger`); no raw
  colors.
- Shared shells live in `shared/ui` (`AdminShell`, `Sidebar`, `FormError`,
  `EmptyState`). Features use HeroUI components directly.
- Form errors go through `shared/ui/FormError` (`role="alert"`); do not rebuild
  the error block inside features.
- Icons: `lucide-react`, 16–18px, decorative ones `aria-hidden`.
- Component docs and API: use the `heroui-react` skill and MCP.

## Navigation and site context

- The sidebar is `shared/ui/Sidebar`, driven by `SITE_NAV_ITEMS`,
  `WORKSPACE_NAV_ITEMS` and `SETTINGS_ITEM` in `shared/ui/nav.ts`. Items whose
  page does not exist yet carry `soon` and render as disabled with a "Soon"
  label instead of a link; remove the flag when the route lands. Site-scoped
  items are prefixed with the current site (`/sites/<id>`), passed down by the
  admin layout as `basePath`; `shared` never imports a feature to find it. The
  current site is the one in the URL or, on a workspace route, the first site
  the switcher shows — the menu works without opening a site first. Dashboard is
  the admin root `/` and is never prefixed with the site; Pages, Templates,
  Media, Tokens and Settings are.
- The current site comes from the URL (`/sites/[siteID]/...`). It is not hidden
  state: links stay shareable and the site is visible in the address bar. The
  site switcher at the top of the sidebar lists the sites the API returns and
  navigates to `/sites/<id>`; it lives in `features/site` and is passed into
  `shared/ui/Sidebar` as a node, so `shared` never imports a feature.
- The user menu in the footer holds the avatar (first letter of the email), the
  email, the role label, a profile link, the light/dark/system toggle and sign
  out.
- Items carrying a `permission` are rendered only when the session has it. The
  site switcher and the sites list show what the API already filtered: a site
  manager sees every site, everyone else only their memberships.
- The site page at `/sites/[siteID]` is gated by its layout: an unknown or
  inaccessible site (the API answers `404`) shows "Site not found" and makes no
  further requests. The page edits the name, manages the domain list and
  deletes the site; every control requires `site:manage` and is hidden without
  it. Deleting asks to type the site name and is irreversible. Pages hang off
  this route at `/sites/[siteID]/pages`; templates follow at
  `/sites/[siteID]/templates`, media and tokens keep `soon` until then.
- Active item by `usePathname` through `isActivePath`; the dashboard entry is
  marked `exact`, so it is not active on its children. On narrow screens the
  sidebar moves into a left `Drawer`; the drawer closes on navigation.
- The content header is `shared/ui/PageHeader`: a sticky bar with the mobile
  menu button and breadcrumbs. `breadcrumbsFor` in `shared/ui/breadcrumbs.ts`
  derives them from the pathname; special labels live in `ROUTE_LABELS`,
  unknown segments are humanized, and every crumb but the last is a link.
  Dynamic names come from `layouts/admin` as a path→label map (the current site
  name today); `shared/ui` stays data-free and shows "Site" until the name
  arrives.

## Themes

- Light and dark via `next-themes` (`ThemeProvider` in `app/providers.tsx`,
  `attribute="class"`, `defaultTheme="light"`, `enableSystem`). One controller
  per app; `suppressHydrationWarning` on `<html>`.
- The toggle is in the user menu: a three-button `ToggleButtonGroup` (Light,
  Dark, System) bound to `useTheme`.
- Colors are semantic HeroUI tokens (`bg-surface`, `text-foreground`,
  `text-muted`, `border-border`).
- The admin theme is independent of the public site theme; never reuse the
  site's custom CSS in the admin.

## Authentication and permissions

- Login at `app/(auth)/login` (view `views/auth/login`).
- Session is an httpOnly cookie `cms_session`; requests use
  `credentials: "include"`. The token is never stored in JS.
- Contract: `POST /api/auth/login`, `POST /api/auth/logout`,
  `GET /api/auth/me`.
- Route protection: `proxy.ts` optimistically checks the cookie and redirects to
  `/login?next=`. A cookie does not prove a permission, so the login page does not
  redirect when a cookie exists; real checks are in the API and `SessionGate`.
  Both are implemented; the `next` parameter is validated to a same-origin path
  before the redirect.
- Client session check: `SessionGate` (wrapper of `layouts/admin`) allows entry
  only with `admin:access` from `GET /api/auth/me`; otherwise it clears the
  cookie via `POST /api/auth/logout` and redirects to `/login?next=<path>`.
- Permissions: `admin:access`, `site:manage`, `content:write`,
  `content:publish`, `media:manage`, `tokens:manage`, `users:manage`. They come
  in `Session.permissions`; a direct visit without the permission shows "No
  access" and does not request the data.
- Users section requires `users:manage`; self-demotion and removing the last
  admin are forbidden by the API → show `409 self_protected` / `409 last_admin`
  through `FormError` and lock those controls in the form.
- Logout: user menu → `POST /api/auth/logout`, reset the session cache, go to
  `/login`.

## Image and runtime

- `frontend/Dockerfile` — multi-stage: `deps` → `dev` → `build` → `prod`
  (Next.js standalone server), base `node:24-alpine`.
- `entrypoint.sh` selects the mode from `BUILD_ENV`: `dev` — dev server,
  `prod` — `node server.js`.
- Compose picks the stage by `BUILD_ENV`. In dev `./frontend` is mounted into
  `/app`; `node_modules` and `.next` live in anonymous volumes. After changing
  `package.json` or the lockfile run `docker compose up -d --build -V`.
- The prod build lives in `/srv` (standalone) and is not mounted. The dev
  container runs as `node` (uid 1000) to avoid root-owned files on the host.
- Port — `FRONTEND_PORT` (default `3000`). Caddy proxies `admin.<domain>` here.
  Liveness — `GET /healthz` → `200 {"status":"ok"}`.
- `APP_DOMAIN` is passed into the container and goes into `allowedDevOrigins`;
  without it Next blocks cross-origin `/_next/hmr` and Fast Refresh breaks.
- Public Next.js variables are only `NEXT_PUBLIC_*` (`NEXT_PUBLIC_API_BASE`,
  default `/api`).

## Conventions

- React 19, function components, hooks; TypeScript strict.
- Server Components by default; `"use client"` only where state, effects or
  event handlers are needed.
- Dependencies only downward: `app` → `views`/`layouts` → `features` →
  `shared`. Features never import each other directly; the public contract is
  `index.ts`.
- Data owner (resource, DTOs, query keys) is the feature; requests go through
  its `api/` and the shared `shared/api` client.
- State: client — Zustand, server data — TanStack Query.
- Secrets and API URLs only from env (`NEXT_PUBLIC_*` for public ones).
- Component and utility tests: Vitest + Testing Library, next to the source.
- **TypeScript 6.0.3**: TS 7 is not supported by `typescript-eslint`; upgrade as
  a separate task once the linter supports it.
- `experimental.turbopackFileSystemCacheForDev` is disabled in `next.config.ts`
  as a temporary workaround for the Next 16.4 HMR reload loop (#100251); revert
  after the Next upgrade.

## Naming (React/TS)

- Layers and features: kebab-case; features singular (`site`, `page`, `content`,
  `media`, `token`, `auth`, `user`).
- Components: PascalCase files (`PageEditor.tsx`, `BlockList.tsx`).
- App Router routes: `page.tsx`, `layout.tsx`, `route.ts`; segments kebab-case.
- Views: `views/<route>.tsx` with a default export, mirroring the route path.
- Layouts: `layouts/<name>.tsx`.
- Hooks: `useXxx` (`usePageVersions.ts`).
- Variables/functions camelCase; types/interfaces PascalCase without `I`.
- Constants UPPER_SNAKE_CASE.
- Zustand stores: `useXxxStore`.

## Skills

- React/Next: `vercel-react-best-practices`.
- HeroUI: `heroui-react`; TypeScript: `typescript-expert`.
- Visual design: `frontend-design`; view transitions:
  `vercel-react-view-transitions`.

## Before committing

- `npm run lint`, `npm run typecheck`, `npm run test`, `npm run build` pass.
- Generated API types are up to date with `api/openapi.yaml`.
