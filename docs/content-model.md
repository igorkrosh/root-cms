# Content model

How a page is stored, edited and published. The decision and its reasoning are
in [ADR 0007](adr/0007-content-model.md); the REST contract is
[`api/openapi.yaml`](../api/openapi.yaml).

## A page

A page belongs to one site and has one public path. The path is absolute,
normalized to lowercase, without a trailing slash; it is unique within the site.
`/api`, `/assets`, `/_`, `/healthz`, `/sitemap.xml` and `/robots.txt` are
reserved. Locale and translated paths are not part of the model yet.

The page row is only the identity: site, path and two pointers. The content is a
revision.

```json
{
  "id": "827d79bc-…",
  "path": "/about",
  "draft_revision_id": "cbb7167e-…",
  "published_revision_id": "cbb7167e-…",
  "published": true,
  "author": { "id": "ed3b2ca2-…", "email": "editor@example.com" }
}
```

The API returns the page author: the author of the first revision. It does not
change when another editor saves, and it is omitted when the user no longer
exists; the admin shows a dash in that case.

## Revisions and publishing

A revision is an immutable snapshot of the whole page: title, SEO, the ordered
block list, the author and a message. Saving inserts a new revision and moves
`draft_revision_id`; it never edits an old one.

| Action | Draft pointer | Published pointer | Public |
|---|---|---|---|
| Create | revision 1 | — | nothing |
| Save | revision 2 | — | nothing |
| Publish | revision 2 | revision 2 | revision 2 |
| Save again | revision 3 | revision 2 | revision 2 |
| Publish | revision 3 | revision 3 | revision 3 |
| Roll back | revision 3 | revision 2 | revision 2 |

Rollback is publishing an older revision: it moves the published pointer and
copies nothing. To continue editing an old revision, load it into the editor and
save; that creates a new draft revision. Hiding a page is unpublishing it: the
published pointer is cleared, the draft and the whole history stay, and the
public URL answers `404` until the page is published again. Deleting a page
cascades its revisions.

## Blocks

A page is an ordered list of blocks:

```json
{
  "id": "b1",
  "type": "hero",
  "props": { "heading": "About us", "align": "center" }
}
```

- `id` is stable within the page; reordering uses it, never the index. The server
  generates a UUID when it is missing and rejects duplicates.
- `type` selects a component. Unknown types are rejected with `422` and a JSON
  Pointer, so an editor never silently loses a block.
- `props` is component data. It is validated against the component's JSON
  Schema; every problem is returned in `problems`, not only the first one.

## Components

Components are Go packages under `backend/theme/components/`. Each has:

- `props.go` — the `Props` struct, which is the only source of truth for the
  schema, plus validation and normalization;
- `<name>.templ` — the markup;
- `definition.go` — the registration used by `theme/registry.go`;
- tests.

`GET /api/v1/components` returns the type, title, description, the JSON Schema
derived from the struct and a valid example. The admin editor builds its forms
from that response, and an agent can compose a page from it alone. A new
component is a code change and a deploy; there is no runtime template editing.

The built-in theme currently ships `hero` and `rich_text`.

## Rich text

`rich_text` stores HTML in `props.html`. It is sanitized on write with the
`bluemonday` allowlist and sanitized again before rendering:

- no `<script>`, event handler attributes or inline styles;
- no `javascript:` URLs;
- unknown markup is stripped, not rejected.

`templ.Raw` exists only in the rich text component; everything else is escaped
by `templ`.

## Layout, head and assets

All pages of the theme share `backend/theme/layouts/base.templ`. It owns the
document:

- `<title>` from `seo.title`, falling back to the revision title;
- `<meta name="description">` from `seo.description`;
- `<link rel="canonical">` from the site's primary host and the page path;
- `<link rel="stylesheet" href="/assets/theme.css">`, embedded in the binary;
- the site header with the site name and the rendered blocks.

Scripts and stylesheet changes ship with the theme. The database can never add
an arbitrary `<script>`, raw `<head>` or template. Per-site styling
(`sites.theme`, `sites.custom_css`) and typed analytics fields are later work.

## Public rendering

A request is resolved in order: `Host` → site (`site_domains`), path → page with
a published revision, blocks → components. An unknown host and an unpublished
path are both `404`; a draft is never reachable. The response carries the
canonical URL and `Cache-Control: public, max-age=0, must-revalidate`.

Rendered HTML is not cached yet. When caching lands, the key includes the
revision id, so publishing and rollback switch keys without a purge.

## Permissions and tenancy

Reading a page requires membership in the site. Saving and deleting require
`content:write`; publishing and rollback require `content:publish`. Every query
runs in a transaction scoped to the site and `pages` / `page_revisions` are
protected by RLS that matches nothing without the scope.

## Example

```bash
# create a page with its first draft
curl -b /tmp/cms.txt -H 'Content-Type: application/json' \
  -d '{"path":"/about","title":"About us"}' \
  https://admin.<domain>/api/v1/sites/$SITE_ID/pages

# save a revision
curl -b /tmp/cms.txt -H 'Content-Type: application/json' \
  -d '{"title":"About us","blocks":[{"type":"hero","props":{"heading":"About us"}}]}' \
  https://admin.<domain>/api/v1/sites/$SITE_ID/pages/$PAGE_ID/revisions

# publish the draft
curl -b /tmp/cms.txt -X POST \
  https://admin.<domain>/api/v1/sites/$SITE_ID/pages/$PAGE_ID/publish
```

## Draft preview

A saved revision can be opened without publishing it. The admin asks the API
for a link:

```bash
curl -b /tmp/cms.txt -H 'Content-Type: application/json' -d '{}' \
  https://admin.<domain>/api/v1/sites/$SITE_ID/pages/$PAGE_ID/preview
# {"url":"https://site-a.localhost/_preview/<token>","path":"/_preview/<token>","expires_at":"..."}
```

- The link is a bearer token: anyone who has it can open the revision until it
  expires (`PREVIEW_TTL`, 15 minutes by default).
- It is revision-scoped, so it can show a historical revision too. Saving again
  produces a new revision and a new link; the old link keeps showing the old
  revision until it expires.
- The preview is rendered on the real site host with the theme, but with
  `Cache-Control: no-store`, `X-Robots-Tag: noindex, nofollow`,
  `Referrer-Policy: no-referrer` and a robots meta tag. It is not in the sitemap
  and never enters the public cache.
- Only saved revisions are previewed. The editor disables Preview while there
  are unsaved changes.
- The admin opens previews in a new tab. The signed link is not an access-control
  list: revoking a membership does not revoke a link already handed out; only
  expiry or rotating `PREVIEW_SECRET` does.
- The decision is in [ADR 0008](adr/0008-draft-preview.md).

## Not implemented yet

Patterns, media and images in props, locales, sitemap, robots and feeds,
rendered-page caching, and per-site theming. Idempotency keys and the audit log
arrive with the agent API. The sidebar and the `AGENTS.md` files mark them as
later work.
