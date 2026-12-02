# 0006 — Admin frontend

- Status: accepted
- Date: 2026-12-01

## Context

The admin panel is one more API client: every capability it has must exist in
the API, and agents use the same endpoints. It will edit pages built from typed
blocks, so forms come from component JSON Schema rather than hand-written
screens per block. Sessions are httpOnly cookies, access is site-scoped, and the
panel must not become a second source of business rules. It is an internal tool
for a small team: accessibility, predictable data fetching and one-way
dependencies matter more than a bespoke design system.

## Decision

- **Next.js 16 App Router with React 19 and TypeScript 6.** Server rendering
  for the shell and route-level composition; `app/` holds route files and
  wiring only.
- **Layers point one way: `app` → `views`/`layouts` → `features` →
  `shared`.** Routes wire, views compose screens, features own domain logic
  and requests, `shared` holds the API client, UI primitives and helpers.
- **HeroUI v3 on Tailwind CSS v4.** Accessible components and tokens out of the
  box; the panel does not grow its own component kit.
- **TanStack Query owns server state.** Cached lists and details, invalidation
  after mutations, explicit loading and error states; there is no global store
  for data the API already returns.
- **Zustand for shared client state when a screen needs it.** Local UI state
  stays in React until two distant components must agree.
- **Types are generated from `api/openapi.yaml`.** `openapi-typescript` writes
  `shared/api/types.gen.ts`; DTOs are not hand-written, so the panel cannot
  drift from the contract.
- **The session is the httpOnly `cms_session` cookie.** JavaScript never reads
  it. `proxy.ts` only redirects when the cookie is absent — optimistic —
  and `SessionGate` asks `/api/auth/me` for the real answer.
- **The site lives in the URL.** `/sites/<siteID>/...` carries the tenant; the
  switcher navigates, and every request is scoped by the API, not by the
  client.
- **The panel enforces nothing.** Permissions are checked by the API; the UI
  hides actions it knows are unavailable, but a hidden button is not a rule.
- **A failed request is the contract's error.** `shared/api` maps
  `{code, message, pointer}` to `ApiError`, so a screen shows the API's reason
  instead of inventing one.

## Consequences

- A contract change means regenerating `types.gen.ts`; a stale file is a review
  blocker.
- Screens own their empty, loading and error states; there is no hidden
  cross-screen data store to fall back on.
- If the panel needs a capability, the API gets an endpoint first. Working
  around a missing endpoint in the UI breaks API parity.
- Zustand is not in the dependency tree yet: it is added with the first screen
  that needs it, and local React state is enough today.
- The block editor will render forms from `/api/v1/components`; the schema is
  served by the API and not duplicated in the frontend.

## Alternatives

- **A client-side SPA (Vite + React Router):** loses server rendering and
  route-level composition for no gain in an internal panel; rejected.
- **The Pages Router:** the older model; rejected in favour of the App Router.
- **Server Actions that touch Postgres directly:** would bypass the REST API
  and break admin/agent parity; rejected.
- **Hand-written DTOs:** they drift from the contract; rejected against one
  generated source of truth.
- **Redux or a global app store:** too much ceremony for lists and forms that
  TanStack Query already caches; Zustand covers the small remainder.
- **shadcn/ui or MUI:** viable; HeroUI is kept for its component set and
  theming with Tailwind v4, so less custom styling is needed.
