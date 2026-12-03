# Content model

How a page is stored, edited and published. The current decision is
[ADR 0009](adr/0009-personal-drafts-and-versions.md); it supersedes the
revision-per-save model of [ADR 0007](adr/0007-content-model.md). The REST
contract is [`api/openapi.yaml`](../api/openapi.yaml).

## A page

A page belongs to one site and has one public path. The path is absolute,
normalized to lowercase, without a trailing slash; it is unique within the site.
`/api`, `/assets`, `/_`, `/healthz`, `/sitemap.xml` and `/robots.txt` are
reserved. Locale and translated paths are not part of the model yet.

The page row is identity plus the published pointer. The content lives in
personal drafts and immutable versions.

```json
{
  "id": "827d79bc-…",
  "path": "/about",
  "title": "About",
  "published": true,
  "published_version_id": "cbb7167e-…",
  "author": { "id": "ed3b2ca2-…", "email": "editor@example.com" },
  "created_at": "2026-12-03T10:00:00Z",
  "updated_at": "2026-12-03T10:05:00Z"
}
```

The API returns the page author (the creator). It is omitted when the user no
longer exists; the admin shows a dash. The title is viewer-specific: the caller's
draft, then the published version, then the path.

## Drafts

A draft is one user's mutable working copy of a page. A page can have one draft
per user; users never see or edit each other's drafts.

- Autosave and the Save button write the same draft. Neither creates a version.
- `draft_version` is an optimistic-locking counter. A save with a stale version is
  `409 draft_conflict` and never overwrites a newer save.
- A conflict can only happen within one user's draft (two tabs, two agents on the
  same account). The resolver has two actions:
  - **Reload** — take the current draft and discard local changes;
  - **Save my version and continue** — the current draft and the local content
    are both snapshotted as versions; the draft becomes the local content. Other
    users are not touched.
- The first draft is created with the page for its creator. Another user starts
  from the published version (or the latest version) on first edit, never from a
  colleague's draft.
- Discarding a draft deletes only that user's working copy; versions stay.

## Versions and publishing

A version is an immutable snapshot: title, SEO, the ordered block list, the
author, a message and timestamps. Versions are created only:

- explicitly from a draft;
- by publishing a draft;
- by resolving a draft conflict (the server and local sides).

`published_at` is set the first time a version becomes a published anchor. The
page keeps `published_version_id`.

| Action | Draft | Version | Published pointer |
|---|---|---|---|
| Create | creator's draft | — | — |
| Autosave / Save | overwritten | — | — |
| Create version | unchanged | new snapshot | — |
| Publish draft | unchanged | new anchor (unless identical to published) | new anchor |
| Publish old version | unchanged | unchanged | old anchor |
| Unpublish | unchanged | unchanged | cleared |

- Publishing a draft identical to the current published version reuses that
  version instead of creating a duplicate.
- Publishing an explicit version moves the pointer. It is the rollback path.
- Starting from a version replaces only the caller's draft; the version itself
  is never edited.
- Deleting a version:
  - the current published version cannot be deleted;
  - a version that was published before requires explicit confirmation;
  - a never-published version can be deleted normally.
- Deleting a page cascades its drafts and versions.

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

- `<title>` from `seo.title`, falling back to the version title;
- `<meta name="description">` from `seo.description`;
- `<link rel="canonical">` from the site's primary host and the page path;
- `<link rel="stylesheet" href="/assets/theme.css?v=<hash>">`, embedded in the
  binary;
- the site header with the site name and the rendered blocks.

Scripts and stylesheet changes ship with the theme. The database can never add an
arbitrary `<script>`, raw `<head>` or template. Per-site styling
(`sites.theme`, `sites.custom_css`) and typed analytics fields are later work.

## Public rendering

A request is resolved in order: `Host` → site (`site_domains`), path → page with
a published version, blocks → components. An unknown host and an unpublished
path are both `404`; drafts are never reachable. The response carries the
canonical URL and `Cache-Control: public, max-age=0, must-revalidate`.

Rendered HTML is not cached yet. When caching lands, the key includes the
published version id, so publishing and rollback switch keys without a purge.

## Permissions and tenancy

Reading a page requires membership in the site. Saving drafts and creating
versions require `content:write`; publishing, unpublishing and deleting versions
require `content:publish`. Every query runs in a transaction scoped to the site;
`pages`, `page_drafts` and `page_versions` are protected by RLS that matches
nothing without the scope.

## Example

```bash
# create a page with the creator's first draft
curl -b /tmp/cms.txt -H 'Content-Type: application/json' \
  -d '{"path":"/about","title":"About us"}' \
  https://admin.<domain>/api/v1/sites/$SITE_ID/pages

# autosave the draft; version is the value returned by the previous read/save
curl -b /tmp/cms.txt -X PUT -H 'Content-Type: application/json' \
  -d '{"title":"About us","blocks":[{"type":"hero","props":{"heading":"About us"}}],"version":1}' \
  https://admin.<domain>/api/v1/sites/$SITE_ID/pages/$PAGE_ID/draft

# snapshot the draft
curl -b /tmp/cms.txt -H 'Content-Type: application/json' \
  -d '{"message":"Before launch"}' \
  https://admin.<domain>/api/v1/sites/$SITE_ID/pages/$PAGE_ID/versions

# publish the draft
curl -b /tmp/cms.txt -X POST \
  https://admin.<domain>/api/v1/sites/$SITE_ID/pages/$PAGE_ID/publish
```

## Draft preview

A draft or version can be opened without publishing it.

```bash
curl -b /tmp/cms.txt -H 'Content-Type: application/json' -d '{}' \
  https://admin.<domain>/api/v1/sites/$SITE_ID/pages/$PAGE_ID/preview
# {"url":"https://site-a.localhost/_preview/<token>","path":"/_preview/<token>","expires_at":"..."}
```

- Without `version_id` the token points at the caller's draft; with it, at that
  version.
- The link is a bearer token: anyone who has it can open the target until it
  expires (`PREVIEW_TTL`, 15 minutes by default).
- The preview is rendered on the real site host with the theme, but with
  `Cache-Control: no-store`, `X-Robots-Tag: noindex, nofollow`,
  `Referrer-Policy: no-referrer` and a robots meta tag. It is not in the sitemap
  and never enters the public cache.
- The editor disables Preview while there are unsaved changes.
- The admin opens previews in a new tab. A signed link is not an access-control
  list: revoking a membership does not revoke a link already handed out; only
  expiry or rotating `PREVIEW_SECRET` does.
- The decision is in [ADR 0008](adr/0008-draft-preview.md).

## Not implemented yet

Patterns, media and images in props, locales, sitemap, robots and feeds,
rendered-page caching, and per-site theming. Idempotency keys and the audit log
arrive with the agent API. Merge/rebase between personal drafts is not planned
for the first version; versions are the handoff.

## Migration note

Migration `0004` resets page storage: it drops `pages` and `page_revisions` and
creates `pages`, `page_drafts` and `page_versions`. The old revision rows are not
copied. Take a database backup before applying it.
