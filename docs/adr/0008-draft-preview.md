# 0008 — Draft preview through signed, short-lived links

- Status: accepted
- Date: 2026-12-03

## Context

Editors and agents need to see a saved draft or version before it is published. The
public renderer serves only the published version, and the admin session cookie
lives on `admin.<domain>`, not on the site domains. A preview therefore cannot
rely on the admin session while rendering on the real site host. Preview links
also need to be usable by an external agent or a manager who is not sitting in
the admin panel.

## Decision

- **A preview is a bearer link with a signed token.** The API creates
  `https://<site-host>/_preview/<token>`; the token is
  `v1.<payload>.<HMAC-SHA256>` and carries the site, page, draft or version, and expiry.
- **The token is target-scoped.** A link shows the draft or the version it was
  created for. A draft link follows that user's current draft; a version link is
  an immutable snapshot. Asking for Preview again produces a new link.
- **The link is short-lived.** The `preview.ttl` setting overrides the lifetime
  and defaults to 15 minutes when the setting is missing, empty or invalid; the
  secret is `PREVIEW_SECRET` in env, separate from `INTERNAL_API_SECRET`, so
  Caddy's internal secret cannot mint preview links. Rotating the secret
  invalidates every link.
- **The renderer trusts only a valid token.** It resolves the host to a site,
  requires the token's site to match, fetches exactly that draft or version and renders
  it with the theme. An invalid, expired, tampered or foreign-site token is a
  `404`.
- **Previews never enter the public path or cache.** The response is
  `Cache-Control: no-store`, `X-Robots-Tag: noindex, nofollow`,
  `Referrer-Policy: no-referrer`; the layout adds a robots meta tag and omits the
  canonical URL. The route is reserved under `/_preview/`, outside page paths.
- **Only saved content is previewed.** The editor disables Preview while there
  are unsaved changes; there is no stateless "render these blocks" endpoint.
- **The admin opens previews in a new tab.** The editor opens a blank tab
  synchronously and navigates it after the API answers, so a popup blocker does
  not eat the window.

## Consequences

- Anyone who has the link can read that draft or version until it expires. A short TTL,
  no-referrer, no-store and noindex limit the exposure, but they do not turn the
  token into an access-control list. A revoked membership does not revoke an
  already-issued link; only expiry or secret rotation does.
- A preview is rendered on the real site host, so relative assets, the theme
  stylesheet and the site chrome behave like production. It is not a public page:
  it has no canonical URL and is not cached.
- Unsaved changes require Save first. Live preview after each keystroke is a
  separate feature.
- The token appears in the URL and therefore in access logs and browser history.
  The short TTL and `Referrer-Policy: no-referrer` are the mitigation.

## Alternatives

- **Session-authenticated preview on the admin host:** no bearer link, but the
  page is rendered on the wrong origin, and it cannot be shared with an external
  agent or a client. Rejected for the first version; it remains a possible
  internal mode.
- **A preview cookie on the site domain:** requires cross-domain cookie handling
  and another auth surface for every site.
- **Stored preview tokens in Postgres/Redis:** enables per-link revocation, but
  adds state and cleanup for a link that already has a short TTL.
- **A stateless endpoint that renders posted blocks:** useful for live editing,
  but it bypasses drafts and versions and is a larger security surface. Deferred.
